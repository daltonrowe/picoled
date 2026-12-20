#!/usr/bin/env node
'use strict';

const { parseArgs } = require('node:util');
const path = require('node:path');
const { PicoLed, toTriple } = require('../lib');

const USAGE = `picoled - control a picoled LED strip over USB serial

usage: picoled [-p PORT | --sim DIR] <command> [args] [options]

commands
  info                      firmware version, lengths, effect list
  status                    everything currently in force
  effects                   list effect names
  ping
  effect <name> [params]    set the base effect
  temp <name> --seconds N | --loops N [params]
                            show an effect temporarily, then revert
  cancel                    end a temporary effect now
  param [params]            tweak the visible effect live
  brightness <0-255>
  gamma on|off
  fade <ms>                 crossfade length, 0 disables
  len <n>                   strip length
  off
  raw [--timeout MS] [--fallback effect|off] [--interpolate on|off] [--exit]
  fill <color> [--hold]     push one raw frame of a colour (--hold keeps it)
  save | load | reset       persist / restore / forget config in flash
  watch                     print device events until ctrl-c

effect params
  --speed F  --period F  --color C  --color2 C  --reverse  --density F  --level F
  colours: "#ff8800", "ff8800" or "255,136,0"

options
  -p, --port PATH   serial device (default: $PICOLED_PORT or first /dev/ttyACM*)
  --sim DIR         talk to the Go simulator run from DIR instead of a device
  --timeout MS      reply timeout (default 1000)
  --json            print raw replies as JSON
  -h, --help
`;

async function main(argv) {
  const { values: o, positionals } = parseArgs({
    args: argv,
    allowPositionals: true,
    options: {
      port: { type: 'string', short: 'p' },
      sim: { type: 'string' },
      timeout: { type: 'string' },
      json: { type: 'boolean' },
      help: { type: 'boolean', short: 'h' },
      speed: { type: 'string' },
      period: { type: 'string' },
      color: { type: 'string' },
      color2: { type: 'string' },
      reverse: { type: 'boolean' },
      density: { type: 'string' },
      level: { type: 'string' },
      seconds: { type: 'string' },
      loops: { type: 'string' },
      fallback: { type: 'string' },
      interpolate: { type: 'string' },
      exit: { type: 'boolean' },
      hold: { type: 'boolean' },
    },
  });
  if (o.help || positionals.length === 0) {
    process.stdout.write(USAGE);
    return 0;
  }
  const [cmd, ...args] = positionals;
  const params = effectParams(o);
  const out = (reply) => process.stdout.write((o.json ? JSON.stringify(reply) : pretty(reply)) + '\n');

  const strip = o.sim
    ? PicoLed.simulator(path.resolve(o.sim), { timeout: num(o.timeout, 5000) })
    : await PicoLed.open(o.port, { timeout: num(o.timeout, 1000) });
  strip.on('error', (e) => { console.error('transport error:', e.message); process.exit(2); });
  if (o.sim) await new Promise((r) => strip.once('hello', r));

  try {
    switch (cmd) {
      case 'info': out(await strip.info()); break;
      case 'status': out(await strip.status()); break;
      case 'ping': out(await strip.ping()); break;
      case 'effects': out((await strip.info()).effects); break;
      case 'effect': need(args, 1, 'effect <name>'); out(await strip.effect(args[0], params)); break;
      case 'temp': {
        need(args, 1, 'temp <name> --seconds N | --loops N');
        out(await strip.temp(args[0], { seconds: num(o.seconds), loops: num(o.loops), ...params }));
        break;
      }
      case 'cancel': out(await strip.cancel()); break;
      case 'param': out(await strip.param(params)); break;
      case 'brightness': need(args, 1, 'brightness <0-255>'); out(await strip.brightness(num(args[0]))); break;
      case 'gamma': need(args, 1, 'gamma on|off'); out(await strip.gamma(onoff(args[0]))); break;
      case 'fade': need(args, 1, 'fade <ms>'); out(await strip.fade(num(args[0]))); break;
      case 'len': need(args, 1, 'len <n>'); out(await strip.length(num(args[0]))); break;
      case 'off': out(await strip.off()); break;
      case 'save': out(await strip.save()); break;
      case 'load': out(await strip.load()); break;
      case 'reset': out(await strip.reset()); break;
      case 'raw': {
        const opts = {};
        if (o.timeout !== undefined) opts.timeout = num(o.timeout);
        if (o.fallback) opts.fallback = o.fallback;
        if (o.interpolate) opts.interpolate = onoff(o.interpolate);
        if (o.exit) opts.enabled = false;
        out(await strip.raw(opts));
        break;
      }
      case 'fill': {
        need(args, 1, 'fill <color>');
        const info = await strip.info();
        const color = toTriple(args[0]);
        strip.fill(color, info.len);
        if (o.hold) {
          process.stdout.write('holding, ctrl-c to stop\n');
          const t = setInterval(() => strip.fill(color, info.len), 500);
          await waitForSignal();
          clearInterval(t);
        }
        break;
      }
      case 'watch': {
        strip.on('event', (e) => out(e));
        process.stdout.write('watching, ctrl-c to stop\n');
        await waitForSignal();
        break;
      }
      default:
        process.stderr.write(`unknown command "${cmd}"\n\n${USAGE}`);
        return 1;
    }
    return 0;
  } finally {
    strip.close();
  }
}

function effectParams(o) {
  const p = {};
  if (o.speed !== undefined) p.speed = num(o.speed);
  if (o.period !== undefined) p.period = num(o.period);
  if (o.color !== undefined) p.color = o.color;
  if (o.color2 !== undefined) p.color2 = o.color2;
  if (o.reverse) p.reverse = true;
  if (o.density !== undefined) p.density = num(o.density);
  if (o.level !== undefined) p.level = num(o.level);
  return p;
}

function num(s, def) {
  if (s === undefined) return def;
  const n = Number(s);
  if (Number.isNaN(n)) throw new Error(`expected a number, got "${s}"`);
  return n;
}

function onoff(s) {
  if (/^(on|true|1|yes)$/i.test(s)) return true;
  if (/^(off|false|0|no)$/i.test(s)) return false;
  throw new Error(`expected on|off, got "${s}"`);
}

function need(args, n, usage) {
  if (args.length < n) throw new Error(`usage: picoled ${usage}`);
}

function pretty(reply) {
  if (Array.isArray(reply)) return reply.join('\n');
  if (reply && typeof reply === 'object') {
    const { ok, id, cmd, ...rest } = reply;
    const keys = Object.keys(rest);
    if (keys.length === 0) return ok === false ? 'error' : 'ok';
    return keys.map((k) => `${k}: ${Array.isArray(rest[k]) ? rest[k].join(', ') : rest[k]}`).join('\n');
  }
  return String(reply);
}

function waitForSignal() {
  return new Promise((resolve) => {
    process.once('SIGINT', resolve);
    process.once('SIGTERM', resolve);
  });
}

main(process.argv.slice(2)).then(
  (code) => process.exit(code),
  (err) => {
    process.stderr.write((err && err.message ? err.message : String(err)) + '\n');
    process.exit(1);
  },
);
