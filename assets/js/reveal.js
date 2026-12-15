// @ts-check
// reveal.js — show/hide password toggle for Input{Reveal: true}.
import { targetOf } from './dom.js';

export function init() {
  document.addEventListener('click', (e) => {
    const b = targetOf(e)?.closest('[data-ruta-reveal]');
    if (!(b instanceof HTMLButtonElement)) return;
    const input = document.getElementById(b.dataset.rutaReveal ?? '');
    if (!(input instanceof HTMLInputElement)) return;
    const show = input.type === 'password';
    input.type = show ? 'text' : 'password';
    b.setAttribute('aria-pressed', String(show));
    b.setAttribute('aria-label', (show ? b.dataset.labelHide : b.dataset.labelShow) ?? '');
  });
}
