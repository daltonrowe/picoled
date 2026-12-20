'use strict';

// End to end against the firmware's host simulator (go run . in the repo).
// Skipped when Go is not installed.

const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const { execFileSync } = require('node:child_process');
const { PicoLed } = require('../lib');

const repo = path.resolve(__dirname, '..', '..', '..');
let haveGo = false;
try {
  execFileSync('go', ['version'], { stdio: 'ignore' });
  haveGo = true;
} catch { /* no go */ }

test('simulator round trip', { skip: !haveGo && 'go not installed' }, async () => {
  const strip = PicoLed.simulator(repo, { timeout: 15000 });
  const events = [];
  strip.on('event', (e) => events.push(e));
  try {
    const hello = await new Promise((resolve, reject) => {
      strip.once('hello', resolve);
      strip.once('error', reject);
      strip.once('close', () => reject(new Error('simulator exited')));
    });
    assert.equal(typeof hello.version, 'string');

    const info = await strip.info();
    assert.ok(info.effects.includes('roll'));
    assert.ok(info.effects.includes('fire'));
    assert.equal(info.len, 30);

    await strip.effect('solid', { color: '#ff0000', speed: 1 });
    await strip.fade(0);
    let st = await strip.status();
    assert.equal(st.effect, 'solid');
    assert.deepEqual(st.color, [255, 0, 0]);

    await strip.temp('breathe', { seconds: 0.2 });
    st = await strip.status();
    assert.equal(st.effect, 'breathe');
    assert.equal(st.base, 'solid');
    await new Promise((r) => setTimeout(r, 400));
    const end = events.find((e) => e.event === 'temp_end');
    assert.ok(end, 'temp_end event');
    assert.equal(end.reason, 'expired');
    assert.equal(end.effect, 'solid');

    await strip.temp('sparkle', { loops: 50 });
    const c = await strip.cancel();
    assert.equal(c.cancelled, true);

    await assert.rejects(strip.effect('nope'), /unknown effect/);
    await assert.rejects(strip.brightness(999), /value must be/);

    strip.fill('#00ff00', 30);
    strip.writeFrame(new Array(30).fill([0, 0, 255]));
    await new Promise((r) => setTimeout(r, 100));
    st = await strip.status();
    assert.equal(st.effect, 'raw');
    assert.equal(st.rawFrames, 2);
    assert.equal(st.rawGaps, 0);
    await strip.raw({ enabled: false });
    st = await strip.status();
    assert.equal(st.effect, 'solid');

    await strip.brightness(100);
    await strip.length(60);
    st = await strip.status();
    assert.equal(st.brightness, 100);
    assert.equal(st.len, 60);
  } finally {
    strip.close();
  }
});
