// @ts-check
// nav.js — keeps the current page visible in a long side navigation.
import { onElement } from './dom.js';

export function init() {
  onElement('.r-nav', (nav) => {
    const current = nav.querySelector('[aria-current="page"]');
    if (!(current instanceof HTMLElement)) return;
    const item = current.getBoundingClientRect();
    const box = nav.getBoundingClientRect();
    if (item.top >= box.top && item.bottom <= box.bottom) return;
    nav.scrollTop += item.top - box.top - (box.height - item.height) / 2;
  });
}
