// @ts-check
// copy.js — CopyField: copy the read-only value and say so on the button for
// a moment; if the clipboard is blocked, select the text instead.
import { targetOf } from './dom.js';

const SHOW_MS = 2000;

/** @param {HTMLButtonElement} btn @param {string} text */
function flash(btn, text) {
  const label = btn.querySelector('span');
  if (!label) return;
  const before = btn.dataset.rutaCopyLabel ?? label.textContent ?? '';
  btn.dataset.rutaCopyLabel = before;
  label.textContent = text;
  clearTimeout(Number(btn.dataset.rutaCopyTimer));
  btn.dataset.rutaCopyTimer = String(setTimeout(() => {
    label.textContent = before;
    delete btn.dataset.rutaCopyLabel;
  }, SHOW_MS));
}

export function init() {
  document.addEventListener('click', async (e) => {
    const btn = targetOf(e)?.closest('[data-ruta-copy]');
    if (!(btn instanceof HTMLButtonElement)) return;
    const field = document.getElementById(btn.dataset.rutaCopy ?? '');
    if (!(field instanceof HTMLInputElement)) return;
    try {
      await navigator.clipboard.writeText(field.value);
      flash(btn, btn.dataset.labelCopied ?? '');
    } catch {
      field.select();
      flash(btn, btn.dataset.labelFailed ?? '');
    }
  });
}
