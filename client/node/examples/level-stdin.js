// Drive the vu effect from numbers on stdin (0..1, one per line). Pipe in
// anything: an audio RMS meter, CPU load, a progress counter.
//
//   while true; do echo $((RANDOM % 100))e-2; sleep 0.05; done | node examples/level-stdin.js
'use strict';

const readline = require('node:readline');
const { PicoLed } = require('../lib');

async function main() {
  const strip = await PicoLed.open(process.env.PICOLED_PORT);
  await strip.effect('vu', { color: '#00ff00', color2: '#ff0000' });
  const rl = readline.createInterface({ input: process.stdin });
  let latest = null;
  rl.on('line', (l) => { const v = Number(l); if (!Number.isNaN(v)) latest = Math.max(0, Math.min(1, v)); });
  rl.on('close', () => { clearInterval(t); strip.close(); });
  // Coalesce to 30 updates/s so a fast producer does not flood the port.
  const t = setInterval(() => {
    if (latest === null) return;
    strip.param({ level: latest }).catch((e) => console.error(e.message));
    latest = null;
  }, 33);
}

main().catch((e) => { console.error(e.message); process.exit(1); });
