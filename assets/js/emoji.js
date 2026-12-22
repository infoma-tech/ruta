// @ts-check
// emoji.js — EmojiInput: a picked emoji fills the field (Datastar bindings
// see the input event), the picker closes and focus returns to the field.
// Arrow keys move between choices; the button's aria-expanded follows the
// popover.
import { onElement } from './dom.js';

let seq = 0;

/** @param {HTMLElement} root */
function setup(root) {
  const input = root.querySelector('.r-input');
  const btn = root.querySelector('.r-emoji-btn');
  const pop = root.querySelector('.r-emoji-pop');
  if (!(input instanceof HTMLInputElement) || !btn || !(pop instanceof HTMLElement)) return;
  // The picker lines up with the field, not with the small button.
  const anchor = `--ruta-emoji-${++seq}`;
  root.style.setProperty('anchor-name', anchor);
  pop.style.setProperty('position-anchor', anchor);
  const opts = () => /** @type {HTMLElement[]} */ ([...pop.querySelectorAll('.r-emoji-opt')]);

  pop.addEventListener('toggle', (e) => {
    const open = e instanceof ToggleEvent && e.newState === 'open';
    btn.setAttribute('aria-expanded', String(open));
    if (!open) return;
    const current = opts().find((o) => o.dataset.value === input.value);
    for (const o of opts()) o.setAttribute('aria-pressed', String(o === current));
    (current ?? opts()[0])?.focus();
  });
  pop.addEventListener('click', (e) => {
    const opt = e.target instanceof Element ? e.target.closest('.r-emoji-opt') : null;
    if (!(opt instanceof HTMLElement)) return;
    input.value = opt.dataset.value || '';
    input.dispatchEvent(new Event('input', { bubbles: true }));
    input.dispatchEvent(new Event('change', { bubbles: true }));
    pop.hidePopover();
    input.focus();
  });
  pop.addEventListener('keydown', (e) => {
    const list = opts();
    const i = list.indexOf(/** @type {HTMLElement} */ (document.activeElement));
    if (i < 0) return;
    const cols = getComputedStyle(pop).gridTemplateColumns.split(' ').length || 1;
    /** @type {Record<string, number>} */
    const step = { ArrowRight: 1, ArrowLeft: -1, ArrowDown: cols, ArrowUp: -cols };
    let next = i;
    if (e.key in step) next = Math.max(0, Math.min(list.length - 1, i + step[e.key]));
    else if (e.key === 'Home') next = 0;
    else if (e.key === 'End') next = list.length - 1;
    else return;
    e.preventDefault();
    list[next]?.focus();
  });
}

export function init() {
  onElement('[data-ruta-emoji]', (el) => { if (el instanceof HTMLElement) setup(el); });
}
