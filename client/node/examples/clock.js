// Time of day lighting: warm and dim at night, bright and cool by day.
// Re-evaluates every minute. Saves nothing; the strip keeps the last
// setting until something else changes it.
'use strict';

const { PicoLed } = require('../lib');

function lerp(a, b, t) { return a + (b - a) * t; }

function forHour(h) {
  // 0..1 "dayness" with a smooth ramp around dawn (6-8) and dusk (18-21)
  let d = 0;
  if (h >= 6 && h < 8) d = (h - 6) / 2;
  else if (h >= 8 && h < 18) d = 1;
  else if (h >= 18 && h < 21) d = 1 - (h - 18) / 3;
  return {
    brightness: Math.round(lerp(25, 255, d)),
    color: [255, Math.round(lerp(120, 240, d)), Math.round(lerp(30, 220, d))],
  };
}

async function main() {
  const strip = await PicoLed.open(process.env.PICOLED_PORT);
  const apply = async () => {
    const now = new Date();
    const { brightness, color } = forHour(now.getHours() + now.getMinutes() / 60);
    await strip.effect('solid', { color });
    await strip.brightness(brightness);
    console.log(`${now.toTimeString().slice(0, 5)} brightness ${brightness} colour ${color}`);
  };
  await apply();
  setInterval(() => apply().catch((e) => console.error(e.message)), 60 * 1000);
}

main().catch((e) => { console.error(e.message); process.exit(1); });
