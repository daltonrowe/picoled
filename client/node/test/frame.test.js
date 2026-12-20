'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { encodeFrame, toRGB, toTriple, MAGIC, MAX_PIXELS } = require('../lib/frame');

test('encodeFrame layout and checksum', () => {
  const fr = encodeFrame(42, Buffer.from([1, 2, 3, 4, 5, 6]));
  assert.equal(fr.length, 4 + 6 + 1);
  assert.equal(fr[0], MAGIC);
  assert.equal(fr[1], 42);
  assert.equal(fr[2], 2);
  assert.equal(fr[3], 0);
  assert.deepEqual([...fr.subarray(4, 10)], [1, 2, 3, 4, 5, 6]);
  let x = 0;
  for (let i = 1; i < fr.length - 1; i++) x ^= fr[i];
  assert.equal(fr[fr.length - 1], x);
  // 300 pixel frame has a two byte count
  const big = encodeFrame(0, Buffer.alloc(MAX_PIXELS * 3));
  assert.equal(big[2], MAX_PIXELS & 0xff);
  assert.equal(big[3], MAX_PIXELS >> 8);
  assert.throws(() => encodeFrame(0, Buffer.alloc((MAX_PIXELS + 1) * 3)), RangeError);
  assert.throws(() => encodeFrame(0, Buffer.alloc(2)), RangeError);
  // seq wraps
  assert.equal(encodeFrame(300, Buffer.alloc(3))[1], 300 & 0xff);
});

test('toRGB accepts common pixel shapes', () => {
  const want = [255, 0, 16, 0, 128, 255];
  assert.deepEqual([...toRGB([[255, 0, 16], [0, 128, 255]])], want);
  assert.deepEqual([...toRGB([{ r: 255, g: 0, b: 16 }, { r: 0, g: 128, b: 255 }])], want);
  assert.deepEqual([...toRGB([0xff0010, 0x0080ff])], want);
  assert.deepEqual([...toRGB(['#ff0010', '0080ff'])], want);
  const u8 = new Uint8Array(want);
  assert.equal(toRGB(u8), u8);
  assert.deepEqual(toTriple('255,0,16'), [255, 0, 16]);
  assert.deepEqual(toTriple([300, -5, 1.6]), [255, 0, 2]);
  assert.throws(() => toTriple('red'), TypeError);
  assert.throws(() => toRGB('nope'), TypeError);
});
