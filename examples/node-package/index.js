// durations reads a duration such as "1h30m" and returns it in milliseconds.

// The units, and how many milliseconds each one is.
export const UNITS = Object.freeze({
  d: 86_400_000,
  h: 3_600_000,
  m: 60_000,
  s: 1_000,
  ms: 1,
});

// One part of a duration: a whole number, then a unit. "ms" comes before "m" and "s", so that
// "5ms" is read as five milliseconds and not as five minutes followed by an "s".
const PART = /(\d+)(ms|d|h|m|s)/y;

// parse returns the duration written in text, such as "1h30m", in milliseconds. A duration is one
// or more parts with nothing between them; each part is a whole number and a unit. It throws a
// TypeError when text is not a string, and a RangeError when it is not a duration.
export function parse(text) {
  if (typeof text !== "string") {
    throw new TypeError(`a duration must be a string, such as "1h30m", not ${typeof text}`);
  }
  if (text === "") {
    throw new RangeError('not a duration: ""');
  }
  let total = 0;
  let at = 0;
  while (at < text.length) {
    PART.lastIndex = at;
    const part = PART.exec(text);
    if (part === null) {
      throw new RangeError(refusal(text, at));
    }
    total += Number(part[1]) * UNITS[part[2]];
    at = PART.lastIndex;
  }
  if (!Number.isSafeInteger(total)) {
    throw new RangeError(`too long to count in milliseconds: "${text}"`);
  }
  return total;
}

// refusal says why text is not a duration, given where in it reading stopped.
function refusal(text, at) {
  if (/^\d*\.\d/.test(text.slice(at))) {
    return `fractions are not supported: "${text}" (write whole numbers of a smaller unit instead)`;
  }
  if (at === 0 && text.startsWith("-")) {
    return `a duration cannot be negative: "${text}"`;
  }
  return `not a duration: "${text}" (write whole numbers with units, such as "1h30m"; the units are d, h, m, s and ms)`;
}
