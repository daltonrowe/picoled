// Stream raw frames from the Pi at 30fps: a software rainbow. The firmware
// interpolates up to 50fps. Run with --sim <repo dir> to use the simulator.
'use strict';

const { PicoLed } = require('../lib');
const { parseArgs } = require('node:util');

function hsv(h, s, v) {
  const i = Math.floor(h * 6);
  const f = h * 6 - i;
  const p = v * (1 - s), q = v * (1 - f * s), t = v * (1 - (1 - f) * s);
  const [r, g, b] = [[v, t, p], [q, v, p], [p, v, t], [p, q, v], [t, p, v], [v, p, q]][i % 6];
  return [r * 255, g * 255, b * 255];
}

async function main() {
  const { values } = parseArgs({ options: { sim: { type: 'string' }, port: { type: 'string', short: 'p' }, fps: { type: 'string' } } });
  const strip = values.sim ? PicoLed.simulator(values.sim, { render: true, timeout: 10000 }) : await PicoLed.open(values.port);
  if (values.sim) await new Promise((r) => strip.once('hello', r));
  const { len } = await strip.info();
  const fps = Number(values.fps || 30);
  const pixels = new Uint8Array(len * 3);
  let phase = 0;
  const timer = setInterval(() => {
    for (let i = 0; i < len; i++) {
      const [r, g, b] = hsv((i / len + phase) % 1, 1, 1);
      pixels[i * 3] = r; pixels[i * 3 + 1] = g; pixels[i * 3 + 2] = b;
    }
    phase = (phase + 0.3 / fps) % 1;
    if (strip.writeFrame(pixels) < 0) console.error('frame dropped (backlog)');
  }, 1000 / fps);
  process.on('SIGINT', async () => {
    clearInterval(timer);
    await strip.raw({ enabled: false }).catch(() => {});
    strip.close();
  });
}

main().catch((e) => { console.error(e.message); process.exit(1); });
