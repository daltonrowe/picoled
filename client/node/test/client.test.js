'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { FakeDevice } = require('./helpers');
const { PicoLedError } = require('../lib');

test('requests carry ids and resolve with the matching reply', async () => {
  const dev = new FakeDevice();
  const strip = dev.client();
  dev.handler = (m) => (m.cmd === 'info' ? { ok: true, cmd: 'info', version: 'x', len: 30, effects: ['a'] } : { ok: true, cmd: m.cmd });
  // reply to the second request first, out of order
  const p1 = strip.ping();
  const p2 = strip.info();
  const [r1, r2] = await Promise.all([p1, p2]);
  assert.equal(r1.ok, true);
  assert.equal(r2.version, 'x');
  assert.equal(dev.lines[0].id, 1);
  assert.equal(dev.lines[1].id, 2);
  assert.equal(strip.lastLength, 30);
  strip.close();
});

test('device errors reject with PicoLedError carrying the reply', async () => {
  const dev = new FakeDevice();
  const strip = dev.client();
  dev.handler = () => ({ ok: false, cmd: 'effect', err: 'unknown effect' });
  await assert.rejects(strip.effect('zzz'), (e) => e instanceof PicoLedError && e.message === 'unknown effect' && e.reply.cmd === 'effect');
  strip.close();
});

test('timeouts reject and clean up', async () => {
  const dev = new FakeDevice();
  const strip = dev.client({ timeout: 20 });
  dev.handler = () => undefined;
  await assert.rejects(strip.ping(), /timeout/);
  assert.equal(strip.pending.size, 0);
  strip.close();
});

test('effect and temp normalise params and drop undefined', async () => {
  const dev = new FakeDevice();
  const strip = dev.client();
  await strip.effect('roll', { speed: 2, color: '#0000ff', reverse: undefined });
  assert.deepEqual(dev.lines[0], { cmd: 'effect', id: 1, name: 'roll', speed: 2, color: [0, 0, 255] });
  await strip.temp('sparkle', { seconds: 3, color2: [1, 2, 3] });
  assert.deepEqual(dev.lines[1], { cmd: 'temp', id: 2, name: 'sparkle', seconds: 3, color2: [1, 2, 3] });
  await strip.temp('sparkle', { loops: 2 });
  assert.deepEqual(dev.lines[2], { cmd: 'temp', id: 3, name: 'sparkle', loops: 2 });
  assert.throws(() => strip.temp('sparkle'), TypeError);
  await strip.brightness(7);
  await strip.gamma(0);
  await strip.fade(100);
  await strip.length(60);
  await strip.raw({ timeout: 500, fallback: 'off', interpolate: false });
  assert.deepEqual(dev.lines.slice(3).map((l) => { const { id, ...r } = l; return r; }), [
    { cmd: 'brightness', value: 7 },
    { cmd: 'gamma', enabled: false },
    { cmd: 'fade', ms: 100 },
    { cmd: 'len', value: 60 },
    { cmd: 'raw', timeout: 500, fallback: 'off', interpolate: false },
  ]);
  strip.close();
});

test('events are emitted by name and generically', async () => {
  const dev = new FakeDevice();
  const strip = dev.client();
  const got = [];
  strip.on('event', (e) => got.push(['event', e.event]));
  strip.on('temp_end', (e) => got.push(['temp_end', e.reason]));
  strip.on('hello', (e) => got.push(['hello', e.version]));
  strip.on('deviceError', (e) => got.push(['deviceError', e.err]));
  strip.on('protocolError', (l) => got.push(['protocolError', l]));
  dev.send({ event: 'hello', version: '1', restored: false });
  dev.send({ event: 'temp_end', reason: 'expired', effect: 'roll' });
  dev.send({ ok: false, err: 'bad json' });
  dev.sendRaw('garbage\r\n\n');
  await new Promise((r) => setImmediate(r));
  assert.deepEqual(got, [
    ['event', 'hello'], ['hello', '1'],
    ['event', 'temp_end'], ['temp_end', 'expired'],
    ['deviceError', 'bad json'],
    ['protocolError', 'garbage'],
  ]);
  assert.equal(strip.hello.version, '1');
  strip.close();
});

test('split and merged lines are reassembled', async () => {
  const dev = new FakeDevice();
  const strip = dev.client();
  const p = strip.ping();
  dev.handler = () => undefined;
  const reply = '{"id":1,"ok":true,"cmd":"ping"}\n{"event":"x"}\n';
  for (const ch of reply) dev.sendRaw(ch);
  const r = await p;
  assert.equal(r.cmd, 'ping');
  strip.close();
});

test('writeFrame encodes frames with incrementing sequence and fill works', async () => {
  const dev = new FakeDevice();
  const strip = dev.client();
  assert.equal(strip.writeFrame([[1, 2, 3], [4, 5, 6]]), 0);
  assert.equal(strip.writeFrame(new Uint8Array([9, 9, 9])), 1);
  strip.seq = 255;
  assert.equal(strip.writeFrame([0xffffff]), 255);
  assert.equal(strip.writeFrame([0]), 0);
  strip.fill('#010203', 4);
  await new Promise((r) => setImmediate(r));
  assert.equal(dev.frames.length, 5);
  assert.ok(dev.frames.every((f) => f.ok));
  assert.deepEqual([...dev.frames[0].rgb], [1, 2, 3, 4, 5, 6]);
  assert.equal(dev.frames[2].seq, 255);
  assert.equal(dev.frames[3].seq, 0);
  assert.equal(dev.frames[4].count, 4);
  assert.deepEqual([...dev.frames[4].rgb.subarray(9)], [1, 2, 3]);
  strip.close();
});

test('close rejects pending requests and emits close once', async () => {
  const dev = new FakeDevice();
  const strip = dev.client();
  dev.handler = () => undefined;
  let closes = 0;
  strip.on('close', () => closes++);
  const p = strip.ping();
  strip.close();
  await assert.rejects(p, /closed/);
  assert.equal(strip.writeFrame([0]), -1);
  await assert.rejects(strip.ping(), /closed/);
  await new Promise((r) => setImmediate(r));
  assert.equal(closes, 1);
});

test('transport close from the device side surfaces as close', async () => {
  const dev = new FakeDevice();
  const strip = dev.client();
  const closed = new Promise((r) => strip.once('close', r));
  dev.handler = () => undefined;
  const p = strip.ping();
  dev.fromDevice.end();
  await closed;
  await assert.rejects(p, /connection closed/);
});
