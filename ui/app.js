import { createSearch } from "./search.js";
let search;
let map;
let marker;
let copyTimer;

Vue.createApp({
    template: "#lookup",
    data() {
        return {
            query: "",
            airport: null,
            active: 0,
            focused: false,
            error: "",
            copyLabel: "Copy URL",
            mapError: false,
            details: null,
            detailError: false,
            expanded: false,
            now: Date.now(),
        };
    },
    computed: {
        runways() {
            return this.details?.runways || [];
        },
        charts() {
            return this.details?.faa_charts;
        },
        chartGroups() {
            const groups = {
                airport_diagrams: "Airport diagrams",
                approaches: "Approaches",
                departures: "Departures",
                arrivals: "Arrivals",
            };
            return Object.keys(groups)
                .filter((key) => this.charts?.[key]?.length)
                .map((key) => ({
                    title: groups[key],
                    links: this.charts[key],
                }));
        },
        inCycle() {
            return (
                this.charts &&
                Date.parse(this.charts.effective_from) <= this.now &&
                this.now < Date.parse(this.charts.effective_until)
            );
        },
        matches() {
            if (!this.airport) return [];
            return search(this.query);
        },
        open() {
            return this.focused && !!this.airport && !!this.query.trim();
        },
        activeId() {
            if (this.open && this.matches.length) return "match-" + this.active;
        },
        endpoint() {
            return "./icao/" + this.airport.icao.toLowerCase() + ".json";
        },
        offset() {
            const value = this.airport.utc_offset;
            let sign = "+";
            if (value < 0) sign = "−";
            const minutes = Math.round(Math.abs(value) * 60);
            return (
                "UTC" +
                sign +
                String(Math.floor(minutes / 60)).padStart(2, "0") +
                ":" +
                String(minutes % 60).padStart(2, "0")
            );
        },
        mapURL() {
            return (
                "https://www.openstreetmap.org/?mlat=" +
                this.airport.latitude +
                "&mlon=" +
                this.airport.longitude
            );
        },
    },
    async mounted() {
        document.addEventListener("keydown", this.shortcut);
        this.clock = setInterval(() => {
            this.now = Date.now();
        }, 60000);
        try {
            const [response, hints] = await Promise.all([
                fetch("./icao.json"),
                fetch("./ui/search-data.json")
                    .then((r) => r.json())
                    .catch(() => ({})),
            ]);
            if (!response.ok) throw new Error(response.status);
            search = createSearch(await response.json(), hints);
            this.airport = search("KATL")[0];
            this.$nextTick(this.showMap);
        } catch {
            this.error = "Could not load airport data.";
        }
    },
    beforeUnmount() {
        clearInterval(this.clock);
        document.removeEventListener("keydown", this.shortcut);
    },
    methods: {
        toggleDetails(event) {
            this.expanded = event.target.open;
            if (this.expanded && !this.details) this.loadDetails();
        },
        async loadDetails() {
            const airport = this.airport;
            this.detailError = false;
            try {
                const response = await fetch(this.endpoint);
                if (!response.ok) throw new Error(response.status);
                const data = await response.json();
                if (data.icao !== airport.icao)
                    throw new Error("Airport mismatch");
                if (this.airport === airport) this.details = data;
            } catch {
                if (this.airport === airport) this.detailError = true;
            }
        },
        surface(value) {
            const code = value.toUpperCase().split("-")[0];
            if (["ASP", "ASPH", "ASPHALT"].includes(code)) return "Asphalt";
            if (["CON", "CONC", "CONCRETE"].includes(code)) return "Concrete";
            if (["GRS", "GRASS"].includes(code)) return "Grass";
            if (["GRVL", "GVL", "GRE"].includes(code)) return "Gravel";
            if (!value || code === "UNK") return "Unknown";
            return value;
        },
        shortcut(event) {
            if (
                event.key === "/" &&
                !event.ctrlKey &&
                !event.metaKey &&
                event.target !== this.$refs.search
            ) {
                event.preventDefault();
                this.$refs.search.focus();
            }
        },
        start() {
            this.focused = true;
            this.active = 0;
        },
        leave(event) {
            if (!event.currentTarget.contains(event.relatedTarget))
                this.focused = false;
        },
        clear() {
            this.query = "";
            this.$refs.search.focus();
        },
        move(step) {
            const count = this.matches.length;
            if (!count) return;
            this.active = (this.active + step + count) % count;
            this.$nextTick(() =>
                document
                    .getElementById(this.activeId)
                    ?.scrollIntoView({ block: "nearest" }),
            );
        },
        select(item) {
            if (!item) return;
            this.airport = item;
            this.details = null;
            this.detailError = false;
            if (this.expanded) this.loadDetails();
            this.query = "";
            this.copyLabel = "Copy URL";
            this.$nextTick(this.showMap);
        },
        showMap() {
            if (!window.L) {
                this.mapError = true;
                return;
            }
            const point = [this.airport.latitude, this.airport.longitude];
            if (!map) {
                map = L.map(this.$refs.map, {
                    scrollWheelZoom: false,
                    attributionControl: false,
                });
                L.control.attribution({ prefix: false }).addTo(map);
                const tiles = L.tileLayer(
                    "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
                    {
                        maxZoom: 19,
                        attribution:
                            '© <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
                    },
                ).addTo(map);
                tiles.on("tileerror", () => {
                    this.mapError = true;
                });
                tiles.on("tileload", () => {
                    this.mapError = false;
                });
                const icon = L.divIcon({
                    className: "pin",
                    iconSize: [48, 48],
                    iconAnchor: [24, 24],
                });
                marker = L.marker(point, { icon }).addTo(map);
                new ResizeObserver(() => map.invalidateSize()).observe(
                    this.$refs.map,
                );
            }
            map.setView(point, 12, { animate: false });
            marker.setLatLng(point).bindTooltip(this.airport.icao);
        },
        async copy() {
            try {
                await navigator.clipboard.writeText(
                    new URL(this.endpoint, document.baseURI).href,
                );
                this.copyLabel = "Copied";
            } catch {
                this.copyLabel = "Copy failed";
            }
            clearTimeout(copyTimer);
            copyTimer = setTimeout(() => {
                this.copyLabel = "Copy URL";
            }, 2000);
        },
    },
}).mount("#app");
