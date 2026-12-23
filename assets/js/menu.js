// @ts-check
// menu.js — keyboard and closing for Menu popovers. Opening moves focus to
// the first item; ArrowDown, ArrowUp, Home and End move between items; using
// an item closes the menu. Esc and focus return come from the popover itself.
import { targetOf } from './dom.js';

const ITEM = '.r-menu-item:not(:disabled):not([aria-disabled=true])';

/**
 * @param {Element} menu
 * @returns {HTMLElement[]}
 */
function itemsOf(menu) {
  return [...menu.querySelectorAll(ITEM)].filter((el) => el instanceof HTMLElement);
}

/**
 * @param {HTMLElement[]} items
 * @param {number} current index of the focused item, -1 when none
 * @param {string} key
 * @returns {HTMLElement | undefined}
 */
function nextItem(items, current, key) {
  const last = items.length - 1;
  switch (key) {
    case 'ArrowDown': return items[current < 0 || current === last ? 0 : current + 1];
    case 'ArrowUp': return items[current <= 0 ? last : current - 1];
    case 'Home': return items[0];
    case 'End': return items[last];
    default: return undefined;
  }
}

export function init() {
  document.addEventListener('click', (e) => {
    const menu = targetOf(e)?.closest('.r-menu-item')?.closest('.r-menu');
    if (menu instanceof HTMLElement && menu.matches(':popover-open')) menu.hidePopover();
  });

  // toggle does not bubble: listen in the capture phase for every menu.
  document.addEventListener('toggle', (e) => {
    const menu = e.target;
    if (!(menu instanceof HTMLElement) || !menu.classList.contains('r-menu')) return;
    if (/** @type {ToggleEvent} */ (e).newState === 'open') itemsOf(menu)[0]?.focus();
  }, true);

  document.addEventListener('keydown', (e) => {
    const menu = targetOf(e)?.closest('.r-menu');
    if (!menu || !menu.matches(':popover-open')) return;
    const items = itemsOf(menu);
    const active = document.activeElement;
    const next = nextItem(items, items.findIndex((el) => el === active), e.key);
    if (!next) return;
    e.preventDefault();
    next.focus();
  });
}
