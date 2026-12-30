import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { createSearch } from "../ui/search.js";

function load(path) {
    return JSON.parse(readFileSync(new URL(path, import.meta.url)));
}

const airports = load("../icao.json");
const search = createSearch(airports, load("../ui/search-data.json"));

for (const query of ["Jacksonville", "jax", "KJAX", "Jax FL"]) {
    assert.equal(search(query)[0].icao, "KJAX", query);
}

for (const query of [
    "Jacksonville, FL",
    "jacksonville fl",
    "Jacksonville Florida",
]) {
    const results = search(query);
    assert.equal(results[0].icao, "KJAX");
    assert.ok(results.some((item) => item.icao === "KVQQ"));
    assert.ok(results.every((item) => item.place.includes(", FL,")));
}
assert.equal(search("Jacksonville NC")[0].icao, "KOAJ");
assert.ok(search("New York").some((item) => item.icao === "KJFK"));
assert.deepEqual(search("Sao Paulo"), search("São Paulo"));
assert.deepEqual(search("zzzzzzzz"), []);
assert.equal(createSearch(airports)("LHR")[0].icao, "EGLL");

for (const query of ["EVB", "kevb", "New Smyrna Beach, FL"]) {
    assert.equal(search(query)[0].icao, "KEVB", query);
}
for (const query of ["PBI", "KPBI", "DJT", "KDJT", "West Palm Beach, FL"]) {
    assert.equal(search(query)[0].icao, "KDJT", query);
}

const inventory = load("../ui/runways.json");
const indexed = new Set(airports.map((airport) => airport.icao));
for (const [code, runways] of Object.entries(inventory)) {
    assert.ok(indexed.has(code), code);
    for (const runway of runways) {
        assert.ok(runway.le_ident && runway.he_ident, code);
        for (const size of [runway.length_ft, runway.width_ft]) {
            assert.ok(
                size === null || (Number.isInteger(size) && size > 0),
                code,
            );
        }
    }
}
assert.equal(inventory.KEVB.length, 3);
assert.equal(inventory.KDJT.length, 3);
assert.equal(inventory.KDJT.find((r) => r.le_ident === "10L").he_ident, "28R");
