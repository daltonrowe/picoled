// Flash a notification over whatever is running, then let the strip
// revert on its own. Good for "build finished" or "doorbell".
//
//   node examples/notify.js ok        green sparkle for 2 seconds
//   node examples/notify.js fail      red breathe for 3 loops
'use strict';

const { PicoLed } = require('../lib');

const kinds = {
  ok: ['sparkle', { seconds: 2, color: '#00ff40', density: 0.6 }],
  fail: ['breathe', { loops: 3, color: '#ff0000', speed: 3 }],
  info: ['chase', { loops: 2, color: '#4080ff', speed: 2 }],
};

async function main() {
  const kind = kinds[process.argv[2]] || kinds.info;
  const strip = await PicoLed.open(process.env.PICOLED_PORT);
  strip.once('temp_end', (e) => console.log(`reverted to ${e.effect} (${e.reason})`));
  await strip.temp(...kind);
  // Wait for the revert so the log line prints, then leave.
  await new Promise((r) => strip.once('temp_end', r));
  strip.close();
}

main().catch((e) => { console.error(e.message); process.exit(1); });
