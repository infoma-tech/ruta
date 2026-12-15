// @ts-check
// menu.js — close a Menu popover after one of its items is used.
import { targetOf } from './dom.js';

export function init() {
  document.addEventListener('click', (e) => {
    const menu = targetOf(e)?.closest('.r-menu-item')?.closest('.r-menu');
    if (menu instanceof HTMLElement && menu.matches(':popover-open')) menu.hidePopover();
  });
}
