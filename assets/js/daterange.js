// @ts-check
// daterange.js — DateRange: the start bounds the end and the end bounds the
// start, on top of the range's own Min and Max.
import { onElement } from './dom.js';

/** @param {Element} root */
function setup(root) {
  const from = root.querySelector('input[data-end=from]');
  const to = root.querySelector('input[data-end=to]');
  if (!(from instanceof HTMLInputElement) || !(to instanceof HTMLInputElement)) return;
  // The server rendered min/max from both values; keep the outer bounds.
  const minDate = from.min;
  const maxDate = to.max;
  const sync = () => {
    to.min = from.value || minDate;
    from.max = to.value || maxDate;
  };
  from.addEventListener('change', sync);
  to.addEventListener('change', sync);
}

export function init() {
  onElement('[data-ruta-daterange]', setup);
}
