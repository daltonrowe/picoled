# picoled

WS2812 (NeoPixel) strip controller firmware for the Raspberry Pi Pico,
driven over USB serial. The point: a Raspberry Pi (or any host) gets
precise LED timing without DMA tricks. The Pico does the bit banging and
runs effects on its own; the host sends short JSON commands, or streams
whole frames when it wants pixel level control.

Written in Go with [TinyGo](https://tinygo.org). A Node.js client lives in
[`client/node`](client/node).

## Hardware

- Raspberry Pi Pico (RP2040). Data line on **GPIO22**, onboard LED is the
  status indicator (blink on traffic, solid 1s on error).
- Up to 300 LEDs per build (`protocol.MaxPixels`); default length 30,
  changeable at runtime with `len`.

## Build and flash

```
make build          # build/picoled.uf2
make flash          # tinygo flash -target=pico (hold BOOTSEL when plugging in)
make monitor        # tinygo monitor
make test           # host side Go tests
make client-test    # Node client tests (incl. simulator end to end)
make sim            # run the firmware logic in your terminal
make lsp            # .vscode/settings.json for gopls + tinygo
```

Needs Go 1.23+ and TinyGo 0.36+. Hardware specific files carry a
`//go:build tinygo` tag; everything else compiles and tests with plain Go.

## Simulator

`go run .` builds a host version that speaks the exact protocol on
stdin/stdout and draws the strip with ANSI colours on stderr:

```
echo '{"cmd":"effect","name":"fire"}' | go run .
```

Env: `PICOLED_STATE=path` persists `save`/`load` to a file,
`PICOLED_QUIET=1` disables drawing, `PICOLED_EXIT_ON_EOF=1` exits when
stdin closes. The Node CLI's `--sim DIR` flag spawns it for you.

## Protocol

One stream, two message kinds. The firmware tolerates `\r\n`, blank
lines and bytes split across USB packets.

### Control: JSON lines

Each command is one JSON object terminated by `\n`, at most 512 bytes.
Every command gets one reply line. Pass an `id` (number or string) and it
is echoed back so replies can be matched. Replies are
`{"ok":true,"cmd":...}` plus any result fields, or
`{"ok":false,"cmd":...,"err":"..."}`. A failed command changes nothing.

Effect parameters, accepted by `effect`, `temp` and `param`:

| field | type | meaning |
|---|---|---|
| `speed` | number > 0 | time multiplier, 1 = native pace |
| `period` | number > 0 | spatial wavelength in LEDs |
| `color`, `color2` | `[r,g,b]` or `"#rrggbb"` | primary / secondary colour |
| `reverse` | bool | flip direction along the strip |
| `density` | 0..1 | effect specific amount (tail length, spark rate...) |
| `level` | 0..1 | external input (vu meter) |

Commands:

| cmd | fields | effect |
|---|---|---|
| `ping` | | |
| `info` | | `version`, `len`, `maxLen`, `fps`, `maxLine`, `effects[]` |
| `status` | | everything in force: `effect`, `base`, `temp`/`tempSeconds`/`tempLoops` (when a temp runs), params, `brightness`, `gamma`, `fade`, `len`, raw mode settings and counters |
| `effect` | `name`, params | set the base effect (ends any temp, leaves raw mode) |
| `temp` | `name`, `seconds` and/or `loops`, params | show an effect for a while, then revert to the base effect. Whichever limit is hit first ends it. A new temp replaces a running one. |
| `cancel` | | end the temp now; replies `cancelled: bool` |
| `param` | params | adjust the visible effect live without restarting it |
| `brightness` | `value` 0..255 | global brightness |
| `gamma` | `enabled` | gamma 2.8 correction (default on) |
| `fade` | `ms` 0..60000 | crossfade on every switch (default 300, 0 = instant) |
| `len` | `value` 1..maxLen | strip length |
| `off` | | base effect = off |
| `raw` | `timeout` ms, `fallback` `"effect"`/`"off"`, `interpolate` bool, `enabled:false` | configure raw mode / leave it |
| `save` / `load` / `reset` | | persist config in flash / re-apply it / forget it and restore defaults |

Unsolicited events (no `id`, have `event`):

| event | fields | when |
|---|---|---|
| `hello` | `version`, `restored` | host opened the port (DTR rose) |
| `temp_end` | `reason` `expired`/`cancelled`/`replaced`, `effect` now showing | a temporary effect stopped |
| `raw_timeout` | `effect` now showing | raw frames stopped arriving |

Effects: `off`, `solid`, `breathe`, `sine`, `roll`, `multiroll`,
`rainbow`, `gradient`, `chase`, `sparkle`, `fire`, `vu`. A "loop" (for
`temp` with `loops`) is one natural cycle: a breath, a traversal, a hue
rotation; one second for the aperiodic ones.

### Raw frames: binary

```
0xA5  seq  count_lo  count_hi  R G B ... (count × 3)  checksum
```

`seq` increments per frame (wraps at 255); `checksum` is the XOR of every
byte from `seq` through the last payload byte. Up to 300 pixels. A frame
is recognised only at the start of a message, so it can be interleaved
with JSON lines. Frames are not acknowledged; `status` carries
`rawFrames`, `rawGaps` (sequence discontinuities), `rawErrors`
(checksum/size failures), `rawSeq` and `rawInterval` (measured host frame
period, ms).

The first frame enters raw mode with a crossfade. If several frames land
in one 20ms tick the newest wins. With `interpolate` on (default) the
Pico blends between the last two host frames across the measured host
interval, so a 10-20fps sender looks smooth at 50fps at the cost of one
host frame of latency. If no frame arrives for `timeout` (default 2s) the
strip falls back to the effect that was running (or to `off`) and emits
`raw_timeout`. Any `effect`/`temp`/`off` command also leaves raw mode.

Short frames leave the remaining LEDs black; long frames are truncated.

### Transport notes

USB CDC ignores baud rate. The host must put the tty in raw mode with
echo off (`stty -F /dev/ttyACM0 raw -echo`), otherwise the kernel echoes
device output back and mangles binary frames. The Node client does this
for you.

The Pico drains USB every 500µs and paces its own output at one 64 byte
packet per millisecond, because TinyGo's CDC driver has a 128 byte
receive ring and an 8 packet transmit ring that both drop on overflow.

## Layout

```
main_pico.go   firmware entry (tinygo)        main_host.go  simulator entry
app/           command dispatch, status LED   engine/       base/temp/raw state, fades, output
effects/       the animations + registry      pixel/        colour maths, gamma, HSV
protocol/      JSON parser, framer, frames    persist/      flash record + stores
serial/        USB CDC drain/pace (tinygo)    wave/         sine primitive
client/node/   Node.js library, CLI, examples tools/lsp     vscode settings generator
```
