// @ts-check
// hint.js — Hint: "Got it" collapses the hint and remembers it; opening it
// again by hand forgets that.
import { onElement, store } from './dom.js';

/** @param {Element} el */
function setup(el) {
  if (!(el instanceof HTMLDetailsElement)) return;
  const key = `ruta-hint:${el.dataset.rutaHint}`;
  if (store.get(key)) el.open = false;
  el.addEventListener('click', (e) => {
    if (e.target instanceof Element && e.target.closest('[data-ruta-hint-hide]')) {
      el.open = false;
      store.set(key, '1');
      el.querySelector('summary')?.focus();
    }
  });
  el.addEventListener('toggle', () => {
    if (el.open) store.set(key, null);
  });
}

export function init() {
  onElement('[data-ruta-hint]', setup);
}
