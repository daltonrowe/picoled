'use strict';

const fs = require('node:fs');
const tty = require('node:tty');
const { EventEmitter } = require('node:events');
const { execFileSync, spawn } = require('node:child_process');

/**
 * A transport is an EventEmitter with events 'data' (Buffer), 'close' and
 * 'error', plus write(Buffer) and close(). Anything shaped like that works
 * with PicoLed, so you can plug in the `serialport` package if you prefer.
 */

/** Wraps a readable/writable pair (child process pipes, PassThrough in tests). */
class StreamTransport extends EventEmitter {
  constructor(readable, writable) {
    super();
    this.readable = readable;
    this.writable = writable;
    this.closed = false;
    readable.on('data', (d) => this.emit('data', d));
    readable.on('end', () => this._close());
    readable.on('close', () => this._close());
    readable.on('error', (e) => this.emit('error', e));
    writable.on('error', (e) => this.emit('error', e));
  }

  write(buf) {
    if (this.closed) return false;
    return this.writable.write(buf);
  }

  close() {
    if (this.closed) return;
    if (this.writable !== process.stdout && this.writable !== process.stderr) {
      try { this.writable.end(); } catch { /* ignore */ }
    }
    if (typeof this.readable.destroy === 'function') this.readable.destroy();
    this._close();
  }

  _close() {
    if (this.closed) return;
    this.closed = true;
    this.emit('close');
  }
}

/**
 * USB CDC serial port via the kernel tty, no native module.
 *
 * The port is opened, then `stty raw -echo` is run while we hold it so the
 * line discipline does not echo or translate bytes (the kernel resets
 * termios when the last handle closes, hence the order). Reads go through
 * tty.ReadStream, which is non-blocking and closes cleanly; writes go
 * through fs.write on our own descriptor, serialised to keep ordering.
 */
class SerialTransport extends EventEmitter {
  constructor(fd, path) {
    super();
    this.fd = fd;
    this.path = path;
    this.closed = false;
    this.queue = Promise.resolve();
    this.pending = 0;

    let rs;
    try {
      rs = new tty.ReadStream(fd);
    } catch (e) {
      // Not a tty (socat pipe, test fixture): fall back to a plain read loop.
      rs = fs.createReadStream('', { fd, autoClose: false });
    }
    this.rs = rs;
    rs.on('data', (d) => this.emit('data', d));
    rs.on('error', (e) => {
      if (this.closed) return;
      // EIO: device unplugged
      this.emit('error', e);
      this.close();
    });
    rs.on('end', () => this.close());
    rs.on('close', () => this.close());
    if (typeof rs.resume === 'function') rs.resume();
  }

  /**
   * @param {string} path e.g. /dev/ttyACM0
   * @param {{stty?: boolean}} [opts] set stty:false if you configured the
   *   line discipline yourself.
   */
  static async open(path, opts = {}) {
    const fd = await fs.promises.open(path, fs.constants.O_RDWR | fs.constants.O_NOCTTY);
    if (opts.stty !== false) {
      try {
        configureTTY(path);
      } catch (e) {
        await fd.close();
        throw e;
      }
    }
    // Hand the raw descriptor over; the FileHandle must not auto-close it.
    const raw = fd.fd;
    const t = new SerialTransport(raw, path);
    t.handle = fd;
    return t;
  }

  write(buf) {
    if (this.closed) return false;
    this.pending += buf.length;
    this.queue = this.queue
      .then(() => writeAll(this.fd, buf))
      .catch((e) => { if (!this.closed) this.emit('error', e); })
      .finally(() => { this.pending -= buf.length; });
    return this.pending < 64 * 1024;
  }

  close() {
    if (this.closed) return;
    this.closed = true;
    try { this.rs.destroy(); } catch { /* ignore */ }
    // Let in-flight writes land before closing the descriptor.
    this.queue.finally(() => {
      if (this.handle) this.handle.close().catch(() => {});
      else fs.close(this.fd, () => {});
      this.emit('close');
    });
  }
}

function writeOnce(fd, buf, off) {
  return new Promise((resolve, reject) => {
    fs.write(fd, buf, off, buf.length - off, null, (err, n) => (err ? reject(err) : resolve(n)));
  });
}

async function writeAll(fd, buf) {
  let off = 0;
  while (off < buf.length) off += await writeOnce(fd, buf, off);
}

/** Put the tty into raw mode with no echo. Linux and macOS. */
function configureTTY(path) {
  const flag = process.platform === 'darwin' ? '-f' : '-F';
  try {
    execFileSync('stty', [flag, path, 'raw', '-echo', '-hupcl'], { stdio: 'ignore' });
  } catch (e) {
    const err = new Error(`could not configure ${path} with stty (${e.message}); pass {stty:false} and configure it yourself, or use a custom transport`);
    err.cause = e;
    throw err;
  }
}

/** Spawn a process that speaks the protocol on stdin/stdout (the Go simulator). */
function spawnTransport(cmd, args = [], opts = {}) {
  const child = spawn(cmd, args, { stdio: ['pipe', 'pipe', opts.stderr || 'ignore'], ...opts });
  const t = new StreamTransport(child.stdout, child.stdin);
  t.child = child;
  child.on('error', (e) => t.emit('error', e));
  child.on('exit', () => t._close());
  const close = t.close.bind(t);
  t.close = () => { close(); if (child.exitCode === null) child.kill(); };
  return t;
}

/** Guess the device path: first /dev/ttyACM* (Linux) or /dev/cu.usbmodem* (macOS). */
function findPort() {
  if (process.env.PICOLED_PORT) return process.env.PICOLED_PORT;
  let names;
  try {
    names = fs.readdirSync('/dev');
  } catch {
    return null;
  }
  const cands = names.filter((n) => /^ttyACM\d+$/.test(n) || /^cu\.usbmodem/.test(n)).sort();
  return cands.length ? `/dev/${cands[0]}` : null;
}

module.exports = { StreamTransport, SerialTransport, spawnTransport, findPort, configureTTY };
