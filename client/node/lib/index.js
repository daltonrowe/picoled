'use strict';

const { PicoLed, PicoLedError } = require('./picoled');
const frame = require('./frame');
const transport = require('./transport');

module.exports = {
  PicoLed,
  PicoLedError,
  open: PicoLed.open,
  simulator: PicoLed.simulator,
  ...frame,
  ...transport,
};
