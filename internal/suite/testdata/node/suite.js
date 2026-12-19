// Tests for node --test --test-reporter=junit to report: see ../README.md. None of them fails,
// so running this file by mistake does no harm.
'use strict';
const { describe, test } = require('node:test');
const assert = require('node:assert');

test('counts words', () => {
  assert.strictEqual('one two'.split(' ').length, 2);
});

test.skip('needs a large file', () => {});

test('skips itself', (t) => {
  t.skip('not on this system');
});

test.todo('splits on tabs');

describe('words', () => {
  test('splits on spaces', () => {
    assert.strictEqual('a b c'.split(' ').length, 3);
  });

  test.skip('reads a 1 GB file', () => {});
});
