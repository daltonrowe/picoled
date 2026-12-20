'use strict';

const { EventEmitter } = require('node:events');
const { encodeFrame, toRGB, toTriple } = require('./frame');
const { SerialTransport, spawnTransport, findPort } = require('./transport');

class PicoLedError extends Error {
  constructor(message, reply) {
    super(message);
    this.name = 'PicoLedError';
    this.reply = reply;
  }
}

/**
 * Client for the picoled firmware.
 *
 * Events:
 *  'event'      every unsolicited message from the device ({event:...})
 *  'hello'      device (re)connected: {version, restored}
 *  'temp_end'   a temporary effect ended: {reason, effect}
 *  'raw_timeout' raw frames stopped and the device fell back: {effect}
 *  'deviceError' the device reported an error we could not match to a request
 *  'protocolError' a line that was not JSON
 *  'error'      transport failure
 *  'close'
 */
class PicoLed extends EventEmitter {
  /**
   * @param {object} transport see transport.js
   * @param {{timeout?: number, maxFrameBacklog?: number}} [opts]
   */
  constructor(transport, opts = {}) {
    super();
    this.transport = transport;
    this.timeout = opts.timeout ?? 1000;
    this.maxFrameBacklog = opts.maxFrameBacklog ?? 8;
    this.pending = new Map();
    this.nextId = 1;
    this.seq = 0;
    this.framesInFlight = 0;
    this.buf = '';
    this.closed = false;
    this.hello = null;

    transport.on('data', (d) => this._onData(d));
    transport.on('error', (e) => this.emit('error', e));
    transport.on('close', () => this._onClose());
  }

  /** Open a serial device. Omit path to pick the first ACM / usbmodem port. */
  static async open(path = findPort(), opts = {}) {
    if (!path) throw new Error('no picoled device found; pass a path or set PICOLED_PORT');
    const t = await SerialTransport.open(path, opts);
    return new PicoLed(t, opts);
  }

  /** Run the firmware's host simulator (`go run .` in the repo) and talk to it. */
  static simulator(repoDir, opts = {}) {
    const t = spawnTransport('go', ['run', '.'], {
      cwd: repoDir,
      env: { ...process.env, PICOLED_QUIET: opts.render ? '' : '1', PICOLED_EXIT_ON_EOF: '1', ...(opts.env || {}) },
      stderr: opts.render ? 'inherit' : 'ignore',
    });
    return new PicoLed(t, opts);
  }

  // ---- requests -------------------------------------------------------

  /**
   * Send a command and await its reply. Resolves with the reply object,
   * rejects with PicoLedError when the device says ok:false.
   */
  request(cmd, fields = {}) {
    if (this.closed) return Promise.reject(new Error('closed'));
    const id = this.nextId++;
    const line = JSON.stringify({ cmd, id, ...stripUndefined(fields) }) + '\n';
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        reject(new PicoLedError(`timeout waiting for reply to ${cmd}`));
      }, this.timeout);
      this.pending.set(id, { resolve, reject, timer, cmd });
      this.transport.write(Buffer.from(line));
    });
  }

  ping() { return this.request('ping'); }
  info() { return this.request('info'); }
  status() { return this.request('status'); }

  /** Set the base effect. params: speed, period, color, color2, reverse, density, level. */
  effect(name, params = {}) { return this.request('effect', { name, ...normParams(params) }); }

  /**
   * Show an effect temporarily, then revert to the base effect.
   * opts.seconds and/or opts.loops, plus any effect params.
   */
  temp(name, opts = {}) {
    const { seconds, loops, ...params } = opts;
    if (seconds === undefined && loops === undefined) throw new TypeError('temp needs seconds or loops');
    return this.request('temp', { name, seconds, loops, ...normParams(params) });
  }

  /** End a temporary effect early. Resolves {cancelled: boolean}. */
  cancel() { return this.request('cancel'); }

  /** Tweak the visible effect's params without restarting it. */
  param(params) { return this.request('param', normParams(params)); }

  brightness(value) { return this.request('brightness', { value }); }
  gamma(enabled) { return this.request('gamma', { enabled: !!enabled }); }
  fade(ms) { return this.request('fade', { ms }); }
  length(value) { return this.request('len', { value }); }
  off() { return this.request('off'); }
  save() { return this.request('save'); }
  load() { return this.request('load'); }
  reset() { return this.request('reset'); }

  /**
   * Configure raw mode: {timeout: ms, fallback: 'effect'|'off', interpolate: bool}.
   * raw({enabled:false}) leaves raw mode now.
   */
  raw(opts = {}) { return this.request('raw', opts); }

  // ---- raw frames -----------------------------------------------------

  /**
   * Push one frame of pixels (see frame.js toRGB for accepted shapes). Not
   * acknowledged. Returns the sequence number used, or -1 if the frame was
   * dropped because the transport is backlogged.
   */
  writeFrame(pixels) {
    if (this.closed) return -1;
    if (this.transport.pending !== undefined && this.transport.pending > this.maxFrameBacklog * 1024) return -1;
    const seq = this.seq;
    this.seq = (this.seq + 1) & 0xff;
    this.transport.write(encodeFrame(seq, toRGB(pixels)));
    return seq;
  }

  /** Fill the strip with one colour via a raw frame. count defaults to the last known length. */
  fill(color, count = this.lastLength || 30) {
    const [r, g, b] = toTriple(color);
    const buf = Buffer.allocUnsafe(count * 3);
    for (let i = 0; i < count; i++) { buf[i * 3] = r; buf[i * 3 + 1] = g; buf[i * 3 + 2] = b; }
    return this.writeFrame(buf);
  }

  // ---- lifecycle ------------------------------------------------------

  close() {
    if (this.closed) return;
    this.closed = true;
    this._rejectAll('closed');
    this.transport.close();
    this._emitClose();
  }

  _onClose() {
    this.closed = true;
    this._rejectAll('connection closed');
    this._emitClose();
  }

  _rejectAll(why) {
    for (const p of this.pending.values()) {
      clearTimeout(p.timer);
      p.reject(new PicoLedError(why));
    }
    this.pending.clear();
  }

  _emitClose() {
    if (this.closeEmitted) return;
    this.closeEmitted = true;
    this.emit('close');
  }

  _onData(chunk) {
    this.buf += chunk.toString('utf8');
    let nl;
    while ((nl = this.buf.indexOf('\n')) >= 0) {
      const line = this.buf.slice(0, nl).replace(/\r$/, '');
      this.buf = this.buf.slice(nl + 1);
      if (line.length === 0) continue;
      let msg;
      try {
        msg = JSON.parse(line);
      } catch {
        this.emit('protocolError', line);
        continue;
      }
      this._onMessage(msg);
    }
    if (this.buf.length > 65536) this.buf = ''; // runaway garbage
  }

  _onMessage(msg) {
    if (msg.event) {
      if (msg.event === 'hello') this.hello = msg;
      this.emit('event', msg);
      this.emit(msg.event, msg);
      return;
    }
    if (msg.id !== undefined && this.pending.has(msg.id)) {
      const p = this.pending.get(msg.id);
      this.pending.delete(msg.id);
      clearTimeout(p.timer);
      if (msg.cmd === 'info' || msg.cmd === 'status' || msg.cmd === 'len') {
        if (typeof msg.len === 'number') this.lastLength = msg.len;
      }
      if (msg.ok === false) p.reject(new PicoLedError(msg.err || 'device error', msg));
      else p.resolve(msg);
      return;
    }
    if (msg.ok === false) this.emit('deviceError', msg);
  }
}

function stripUndefined(o) {
  const out = {};
  for (const [k, v] of Object.entries(o)) if (v !== undefined) out[k] = v;
  return out;
}

/** Normalise effect params: colours to [r,g,b], drop undefined. */
function normParams(p) {
  const out = stripUndefined(p);
  if (out.color !== undefined) out.color = toTriple(out.color);
  if (out.color2 !== undefined) out.color2 = toTriple(out.color2);
  return out;
}

module.exports = { PicoLed, PicoLedError, normParams };
