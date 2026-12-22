// @ts-check
// pin.js — MapPin: apply the pin color from data-ruta-pin-color through the
// CSSOM, so pages need no inline style (and no style-src 'unsafe-inline').
import { onElement } from './dom.js';

const HEX = /^#(?:[0-9a-f]{3}|[0-9a-f]{6})$/i;

export function init() {
  onElement('[data-ruta-pin-color]', (el) => {
    const color = el.getAttribute('data-ruta-pin-color') || '';
    if (el instanceof HTMLElement && HEX.test(color)) el.style.setProperty('--r-pin', color);
  });
}
