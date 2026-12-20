# picoled (Node.js client)

Talk to a [picoled](../../) controller over USB serial. Zero dependencies:
the serial port is the kernel tty opened with `fs`, configured with
`stty`, read through `tty.ReadStream`. Linux and macOS. On Windows (or if
you'd rather use the `serialport` package) hand `new PicoLed(transport)`
anything with `write(buf)`, `close()` and `data`/`close`/`error` events.

```js
const { PicoLed } = require('picoled');

const strip = await PicoLed.open();            // first /dev/ttyACM* or $PICOLED_PORT
const info = await strip.info();               // { version, len, maxLen, fps, effects }

await strip.effect('rainbow', { speed: 1.5 });
await strip.brightness(128);

// Show something for a while, then go back to the rainbow automatically.
await strip.temp('sparkle', { seconds: 3, color: '#ffffff' });
await strip.temp('breathe', { loops: 2, color: [255, 0, 0] });
strip.on('temp_end', ({ reason, effect }) => console.log(reason, effect));

// Or drive every pixel yourself. Frames are not acknowledged.
strip.writeFrame([[255, 0, 0], [0, 255, 0], [0, 0, 255]]);   // also Buffer, 0xRRGGBB, '#rrggbb', {r,g,b}
strip.fill('#202020', info.len);

strip.close();
```

Every request resolves with the device's reply object or rejects with a
`PicoLedError` whose `.reply` holds what the device said. Requests carry
ids, so replies are matched even when they arrive out of order with
events.

## API

| method | command | notes |
|---|---|---|
| `info()` / `status()` / `ping()` | | |
| `effect(name, params)` | `effect` | params: `speed`, `period`, `color`, `color2`, `reverse`, `density`, `level` |
| `temp(name, {seconds, loops, ...params})` | `temp` | reverts to the base effect; whichever limit hits first wins |
| `cancel()` | `cancel` | resolves `{cancelled}` |
| `param(params)` | `param` | live tweak of the visible effect, no restart |
| `brightness(0..255)` `gamma(bool)` `fade(ms)` `length(n)` `off()` | | |
| `raw({timeout, fallback, interpolate, enabled})` | `raw` | configure raw mode; `enabled:false` leaves it |
| `writeFrame(pixels)` / `fill(color, n)` | binary frame | returns the sequence number, or -1 if backlogged |
| `save()` `load()` `reset()` | | persist in the Pico's flash |

Events: `hello` (device connected: `{version, restored}`), `temp_end`
(`{reason: expired|cancelled|replaced, effect}`), `raw_timeout`
(`{effect}`), plus `event` for all of them, `deviceError`, `protocolError`,
`error`, `close`.

## CLI

```
npx picoled info
npx picoled effect fire --density 0.8 --color ff6000
npx picoled temp chase --loops 3 --color 00ffff
npx picoled brightness 64
npx picoled fill 300030 --hold
npx picoled watch
npx picoled --sim ../..  status        # run against the Go simulator
```

`picoled --help` lists everything.

## Examples

- `examples/rainbow-stream.js`: raw frames at 30fps from the host.
- `examples/notify.js`: temporary effect as a notification.
- `examples/level-stdin.js`: pipe numbers in, drive the `vu` meter.
- `examples/clock.js`: brightness and colour by time of day.

## Tests

`npm test`. The simulator test runs the firmware's host build (`go run .`)
and is skipped if Go is missing.
