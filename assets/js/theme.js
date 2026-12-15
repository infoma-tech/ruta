// @ts-check
// theme.js — three-way theme switch (system, light, dark) for ThemeSwitch.
import { onElement, store, targetOf } from './dom.js';

const root = document.documentElement;
const dark = matchMedia('(prefers-color-scheme: dark)');

/** @param {string} pref */
function apply(pref) {
  root.dataset.themePref = pref;
  root.dataset.theme = pref === 'system' ? (dark.matches ? 'dark' : 'light') : pref;
  for (const b of document.querySelectorAll('[data-ruta-theme] [data-value]')) {
    if (b instanceof HTMLElement) b.setAttribute('aria-pressed', String(b.dataset.value === pref));
  }
}

export function init() {
  dark.addEventListener('change', () => {
    if (root.dataset.themePref === 'system') apply('system');
  });
  onElement('[data-ruta-theme]', (group) => {
    group.addEventListener('click', (e) => {
      const b = targetOf(e)?.closest('[data-value]');
      if (!(b instanceof HTMLElement)) return;
      const pref = b.dataset.value ?? 'system';
      store.set('ruta-theme', pref === 'system' ? null : pref);
      apply(pref);
    });
    apply(root.dataset.themePref || 'system');
  });
}
