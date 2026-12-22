// @ts-check
// tags.js — TagsInput: add values on Enter, comma (unless data-split=lines),
// paste and blur; remove
// with the × button or Backspace in the empty field.
import { onElement } from './dom.js';

const SVG = 'http://www.w3.org/2000/svg';

/** The Lucide "x" icon, built without parsing markup. */
function xIcon() {
  const svg = document.createElementNS(SVG, 'svg');
  for (const [k, v] of Object.entries({
    class: 'r-icon', viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor',
    'stroke-width': '2', 'stroke-linecap': 'round', 'stroke-linejoin': 'round',
    'aria-hidden': 'true', focusable: 'false',
  })) svg.setAttribute(k, v);
  for (const d of ['M18 6 6 18', 'm6 6 12 12']) {
    const p = document.createElementNS(SVG, 'path');
    p.setAttribute('d', d);
    svg.append(p);
  }
  return svg;
}

/** @param {HTMLElement} root */
function setup(root) {
  const list = root.querySelector('.r-tags-list');
  const input = root.querySelector('.r-tags-input');
  if (!list || !(input instanceof HTMLInputElement)) return;
  const name = root.dataset.name || '';
  const removeLabel = root.dataset.removeLabel || 'Remove';
  // data-split="lines": values are phrases and may contain commas.
  const lines = root.dataset.split === 'lines';
  const separators = lines ? /\n/ : /[,;\n]/;

  const values = () => [...list.querySelectorAll('input[type=hidden]')].map((i) => i instanceof HTMLInputElement ? i.value : '');
  const changed = () => root.dispatchEvent(new Event('change', { bubbles: true }));

  /** @param {string} text */
  const add = (text) => {
    let added = false;
    for (const raw of text.split(separators)) {
      const v = raw.trim();
      if (!v || values().includes(v)) continue;
      const li = document.createElement('li');
      li.className = 'r-tag';
      const label = document.createElement('span');
      label.textContent = v;
      const x = document.createElement('button');
      x.type = 'button';
      x.className = 'r-tag-x';
      x.setAttribute('aria-label', `${removeLabel} ${v}`);
      x.append(xIcon());
      const hidden = document.createElement('input');
      hidden.type = 'hidden';
      hidden.name = name;
      hidden.value = v;
      li.append(label, x, hidden);
      list.append(li);
      added = true;
    }
    if (added) changed();
  };

  const commit = () => {
    if (!input.value.trim()) return false;
    add(input.value);
    input.value = '';
    return true;
  };

  input.addEventListener('keydown', (e) => {
    const ends = e.key === 'Enter' || (e.key === ',' && !lines);
    if (ends && !e.isComposing) {
      if (commit() || e.key === ',') e.preventDefault();
    } else if (e.key === 'Backspace' && input.value === '') {
      const last = list.lastElementChild;
      if (last) { last.remove(); changed(); }
    }
  });
  input.addEventListener('input', (e) => {
    // A suggestion picked from the datalist arrives as a replacement.
    if (e instanceof InputEvent && e.inputType === 'insertReplacementText') commit();
  });
  input.addEventListener('paste', (e) => {
    const text = e.clipboardData?.getData('text') || '';
    if (!separators.test(text)) return;
    e.preventDefault();
    add(input.value + text);
    input.value = '';
  });
  input.addEventListener('blur', commit);
  root.addEventListener('click', (e) => {
    const x = e.target instanceof Element ? e.target.closest('.r-tag-x') : null;
    if (x) {
      x.closest('.r-tag')?.remove();
      changed();
      input.focus();
    } else if (e.target === root || e.target === list) {
      input.focus();
    }
  });
}

export function init() {
  onElement('[data-ruta-tags]', (el) => { if (el instanceof HTMLElement) setup(el); });
}
