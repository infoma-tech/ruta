// @ts-check
// theme.js — the theme preference (system, light, dark) behind ThemeSwitch and
// ThemeToggle. Applications change it from script with the ruta:theme event
// and follow it with ruta:theme-change.
import { onElement, store, targetOf } from './dom.js';

/**
 * Sets the theme. detail.pref is 'system', 'light' or 'dark'; without it the
 * theme moves on to the next one. Dispatch it on document.
 */
export const THEME_EVENT = 'ruta:theme';
/** Fired on document after the preference changes; detail.pref is the new one. */
export const THEME_CHANGE_EVENT = 'ruta:theme-change';

const prefs = ['system', 'light', 'dark'];
const root = document.documentElement;
const dark = matchMedia('(prefers-color-scheme: dark)');

const current = () => root.dataset.themePref || 'system';

/** Shows the current preference on every control. */
function sync() {
  const pref = current();
  for (const b of document.querySelectorAll('[data-ruta-theme] [data-value]')) {
    if (b instanceof HTMLElement) b.setAttribute('aria-pressed', String(b.dataset.value === pref));
  }
  for (const b of document.querySelectorAll('[data-ruta-theme-toggle]')) {
    if (!(b instanceof HTMLElement)) continue;
    const icon = b.querySelector(`[data-pref="${pref}"]`);
    const label = `${b.dataset.rutaThemeToggle}: ${icon instanceof HTMLElement ? icon.dataset.label : pref}`;
    b.setAttribute('aria-label', label);
    b.title = label;
  }
}

/** @param {string} pref */
function apply(pref) {
  root.dataset.themePref = pref;
  root.dataset.theme = pref === 'system' ? (dark.matches ? 'dark' : 'light') : pref;
  sync();
}

/** @param {string} [pref] */
function choose(pref) {
  const next = pref ?? prefs[(prefs.indexOf(current()) + 1) % prefs.length];
  if (!prefs.includes(next)) return;
  store.set('ruta-theme', next === 'system' ? null : next);
  apply(next);
  document.dispatchEvent(new CustomEvent(THEME_CHANGE_EVENT, { detail: { pref: next } }));
}

export function init() {
  dark.addEventListener('change', () => {
    if (current() === 'system') apply('system');
  });
  document.addEventListener(THEME_EVENT, (e) => choose(e instanceof CustomEvent ? e.detail?.pref : undefined));
  onElement('[data-ruta-theme]', (group) => {
    group.addEventListener('click', (e) => {
      const b = targetOf(e)?.closest('[data-value]');
      if (b instanceof HTMLElement) choose(b.dataset.value);
    });
    apply(current());
  });
  onElement('[data-ruta-theme-toggle]', (b) => {
    b.addEventListener('click', () => choose());
    sync();
  });
}
