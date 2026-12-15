// @ts-check
// toast.js — move toasts into the live region and run their timers.
import { onElement } from './dom.js';

/** @type {Record<string, number>} */
const delay = { success: 5000, info: 5000, warning: 8000 };

const region = () => document.getElementById('ruta-toasts');

/** @param {Element} t */
function initToast(t) {
  if (!(t instanceof HTMLElement)) return;
  const r = region();
  if (r && t.parentElement !== r) r.append(t);
  const remove = () => {
    t.dataset.leaving = '';
    setTimeout(() => t.remove(), 200);
  };
  t.querySelector('.r-toast-x')?.addEventListener('click', remove);
  const ms = delay[t.dataset.rutaToast ?? ''];
  if (!ms) return;
  let timer = setTimeout(remove, ms);
  const pause = () => clearTimeout(timer);
  const resume = () => {
    if (!t.matches(':hover, :focus-within')) timer = setTimeout(remove, ms);
  };
  t.addEventListener('pointerenter', pause);
  t.addEventListener('focusin', pause);
  t.addEventListener('pointerleave', resume);
  t.addEventListener('focusout', resume);
}

export function init() {
  onElement('[data-ruta-toast]', initToast);
  // A modal makes everything outside it inert, toasts included: move the
  // region into the open modal and back when it closes.
  document.addEventListener('toggle', (e) => {
    const d = e.target;
    const r = region();
    if (!(d instanceof HTMLDialogElement) || !r) return;
    if (d.open && d.matches(':modal')) d.append(r);
    else if (r.parentElement === d) document.body.append(r);
  }, true);
}
