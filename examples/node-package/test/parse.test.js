import { test } from "node:test";
import assert from "node:assert/strict";

import { parse, UNITS } from "../index.js";

test("reads each unit", () => {
  assert.equal(parse("250ms"), 250);
  assert.equal(parse("90s"), 90_000);
  assert.equal(parse("45m"), 2_700_000);
  assert.equal(parse("2h"), 7_200_000);
  assert.equal(parse("1d"), 86_400_000);
});

test("adds up the parts", () => {
  assert.equal(parse("1h30m"), 5_400_000);
  assert.equal(parse("1m30s"), 90_000);
  assert.equal(parse("1d2h3m4s5ms"), 93_784_005);
});

test("takes the parts in any order, and repeats", () => {
  assert.equal(parse("30m1h"), parse("1h30m"));
  assert.equal(parse("1h1h"), parse("2h"));
});

test("refuses text that is not a duration", () => {
  for (const text of ["", "h", "10", "10 m", "1h 30m", "ten minutes", "1H", "5w", "1hh"]) {
    assert.throws(() => parse(text), RangeError, JSON.stringify(text));
  }
});

test("refuses a duration too long to count exactly", () => {
  const most = Number.MAX_SAFE_INTEGER;
  assert.equal(parse(`${most}ms`), most);
  assert.throws(() => parse(`${most + 1}ms`), RangeError);
  assert.throws(() => parse("104249992d"), RangeError);
});

test("refuses what is not a string", () => {
  for (const value of [90, null, undefined, ["1h"]]) {
    assert.throws(() => parse(value), TypeError);
  }
});

test("names every unit it reads", () => {
  assert.deepEqual(Object.keys(UNITS), ["d", "h", "m", "s", "ms"]);
});

// Temporal is the new date and time API of JavaScript. Node 22, the Node this example supports,
// has it only as an unfinished experiment behind the --harmony-temporal flag, so this test is
// skipped. Remove .skip once the example needs a Node that has Temporal without a flag.
test.skip("agrees with Temporal.Duration", () => {
  for (const [text, iso] of [
    ["1h30m", "PT1H30M"],
    ["90s", "PT90S"],
    ["250ms", "PT0.25S"],
  ]) {
    assert.equal(parse(text), Temporal.Duration.from(iso).total({ unit: "milliseconds" }));
  }
});
