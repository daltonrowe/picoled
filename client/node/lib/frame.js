'use strict';

// Binary pixel frame, mirroring protocol/frame.go in the firmware:
//   0xA5, seq, count lo, count hi, R G B * count, XOR(seq..last payload byte)
const MAGIC = 0xa5;
const MAX_PIXELS = 300;
const HEADER = 4;

function checksum(buf, start, end) {
  let x = 0;
  for (let i = start; i < end; i++) x ^= buf[i];
  return x;
}

/**
 * Encode a raw frame.
 * @param {number} seq 0..255
 * @param {Uint8Array} rgb count*3 bytes
 * @returns {Buffer}
 */
function encodeFrame(seq, rgb) {
  const count = Math.floor(rgb.length / 3);
  if (count < 1) throw new RangeError('frame needs at least one pixel');
  if (count > MAX_PIXELS) throw new RangeError(`frame has ${count} pixels, max ${MAX_PIXELS}`);
  const out = Buffer.allocUnsafe(HEADER + count * 3 + 1);
  out[0] = MAGIC;
  out[1] = seq & 0xff;
  out[2] = count & 0xff;
  out[3] = (count >> 8) & 0xff;
  out.set(rgb.subarray(0, count * 3), HEADER);
  out[out.length - 1] = checksum(out, 1, out.length - 1);
  return out;
}

function clamp8(v) {
  v = Math.round(Number(v));
  return v <= 0 ? 0 : v >= 255 ? 255 : v;
}

/**
 * Accept the pixel shapes people actually have and return packed RGB bytes:
 *  - Buffer / Uint8Array of RGB bytes (returned as-is)
 *  - array of [r,g,b]
 *  - array of {r,g,b}
 *  - array of 0xRRGGBB numbers
 *  - array of "#rrggbb" strings
 */
function toRGB(pixels) {
  if (pixels instanceof Uint8Array) return pixels;
  if (!Array.isArray(pixels)) throw new TypeError('pixels must be an array or Uint8Array');
  const out = Buffer.allocUnsafe(pixels.length * 3);
  for (let i = 0; i < pixels.length; i++) {
    const [r, g, b] = toTriple(pixels[i]);
    out[i * 3] = r;
    out[i * 3 + 1] = g;
    out[i * 3 + 2] = b;
  }
  return out;
}

/** Parse one colour in any accepted shape to [r,g,b]. */
function toTriple(c) {
  if (Array.isArray(c)) return [clamp8(c[0]), clamp8(c[1]), clamp8(c[2])];
  if (typeof c === 'number') return [(c >> 16) & 0xff, (c >> 8) & 0xff, c & 0xff];
  if (typeof c === 'string') {
    const s = c.startsWith('#') ? c.slice(1) : c;
    if (/^[0-9a-fA-F]{6}$/.test(s)) {
      const n = parseInt(s, 16);
      return [(n >> 16) & 0xff, (n >> 8) & 0xff, n & 0xff];
    }
    const parts = s.split(',');
    if (parts.length === 3) return parts.map(clamp8);
    throw new TypeError(`bad colour "${c}"`);
  }
  if (c && typeof c === 'object') return [clamp8(c.r), clamp8(c.g), clamp8(c.b)];
  throw new TypeError(`bad colour ${String(c)}`);
}

module.exports = { MAGIC, MAX_PIXELS, HEADER, encodeFrame, checksum, toRGB, toTriple };
