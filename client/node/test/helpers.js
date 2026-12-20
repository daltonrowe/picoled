'use strict';

const { PassThrough } = require('node:stream');
const { StreamTransport } = require('../lib/transport');
const { PicoLed } = require('../lib/picoled');
const { MAGIC, HEADER, checksum } = require('../lib/frame');

/**
 * A fake device good enough to test the client: acks JSON lines, parses
 * raw frames, and lets tests inject events. Mirrors the firmware's
 * framing rules.
 */
class FakeDevice {
  constructor() {
    this.toDevice = new PassThrough();
    this.fromDevice = new PassThrough();
    this.lines = [];
    this.frames = [];
    this.handler = null; // (msg) => reply object | undefined
    this.buf = Buffer.alloc(0);
    this.toDevice.on('data', (d) => this._feed(d));
  }

  transport() {
    return new StreamTransport(this.fromDevice, this.toDevice);
  }

  client(opts) {
    return new PicoLed(this.transport(), opts);
  }

  send(obj) {
    this.fromDevice.write(JSON.stringify(obj) + '\n');
  }

  sendRaw(text) {
    this.fromDevice.write(text);
  }

  _feed(d) {
    this.buf = Buffer.concat([this.buf, d]);
    for (;;) {
      if (this.buf.length === 0) return;
      if (this.buf[0] === MAGIC) {
        if (this.buf.length < HEADER) return;
        const count = this.buf[2] | (this.buf[3] << 8);
        const total = HEADER + count * 3 + 1;
        if (this.buf.length < total) return;
        const fr = this.buf.subarray(0, total);
        const ok = checksum(fr, 1, total - 1) === fr[total - 1];
        this.frames.push({ seq: fr[1], count, ok, rgb: Buffer.from(fr.subarray(HEADER, total - 1)) });
        this.buf = this.buf.subarray(total);
        continue;
      }
      const nl = this.buf.indexOf(0x0a);
      if (nl < 0) return;
      const line = this.buf.subarray(0, nl).toString();
      this.buf = this.buf.subarray(nl + 1);
      const msg = JSON.parse(line);
      this.lines.push(msg);
      const reply = this.handler ? this.handler(msg) : { ok: true, cmd: msg.cmd };
      if (reply !== undefined) {
        if (reply.id === undefined && msg.id !== undefined) reply.id = msg.id;
        this.send(reply);
      }
    }
  }
}

module.exports = { FakeDevice };
