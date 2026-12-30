function normalize(value) {
    return value
        .normalize("NFD")
        .replace(/\p{M}/gu, "")
        .toLowerCase()
        .replace(/[^\p{L}\p{N}]+/gu, " ")
        .trim();
}

export function createSearch(data, hints = {}) {
    const scheduled = new Set(hints.scheduled);
    const states = new Map();
    const aliases = new Map();
    for (const [abbr, state] of Object.entries(hints.states || {})) {
        aliases.set(abbr.toLowerCase(), abbr);
        aliases.set(normalize(state.name), abbr);
        for (const code of state.codes) states.set(code, abbr);
    }

    const entries = [];
    for (const airport of data) {
        if (!airport.icao || airport._csv_row === "id") continue;
        const state = states.get(airport.icao);
        let city = airport.city;
        if (state && city.endsWith(" " + state))
            city = city.slice(0, -3).replace(/,$/, "");
        const place = [city, state, airport.country].filter(Boolean).join(", ");
        const item = { ...airport, place };
        const codes = [airport.icao, airport.iata].map(normalize);
        if (airport.icao === "KEVB") codes.push("evb");
        if (airport.icao === "KDJT")
            codes.push("kpbi", "pbi", "palm beach international airport");
        const name = normalize(airport.airport_name);
        const fields = [
            ...codes,
            normalize(city),
            name,
            normalize(airport.country),
        ];
        entries.push({
            item,
            state,
            codes,
            name,
            city: normalize(city),
            text: fields.join(" "),
            scheduled: scheduled.has(airport.icao),
        });
    }

    return function search(query) {
        const term = normalize(query);
        if (!term) return [];
        let phrase = term;
        let state;
        // A full state name can also be a city, as in New York.
        const wholePlace =
            term.length > 2 && entries.some((entry) => entry.city === term);
        for (let i = 0; !wholePlace && i < term.length; i++) {
            if (i && term[i - 1] !== " ") continue;
            state = aliases.get(term.slice(i));
            if (state) {
                phrase = term.slice(0, i).trim();
                break;
            }
        }
        const words = phrase.split(" ");
        const results = [];
        for (const entry of entries) {
            if (state && entry.state !== state) continue;
            if (!words.every((word) => entry.text.includes(word))) continue;
            let score = 0;
            if (entry.codes.includes(phrase) && phrase) score += 100;
            else if (entry.codes.some((code) => code.startsWith(phrase)))
                score += 6;
            if (entry.city === phrase) score += 12;
            if (entry.city.startsWith(phrase)) score += 5;
            if (entry.name.startsWith(phrase)) score += 4;
            if (entry.scheduled) score += 8;
            if (entry.name.includes("international")) score += 2;
            results.push({ item: entry.item, score });
        }
        results.sort(
            (a, b) =>
                b.score - a.score ||
                a.item.airport_name.localeCompare(b.item.airport_name),
        );
        return results.slice(0, 12).map((result) => result.item);
    };
}
