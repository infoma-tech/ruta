// @ts-check
// toast.js — move toasts into the live region, run their timers, and show
// toasts requested from script (the ruta:toast event).
import { onElement } from './dom.js';

/** Event that shows a toast: detail is { tone, message }. */
export const TOAST_EVENT = 'ruta:toast';
/** Event that removes every toast, e.g. when the app swaps the page. */
export const TOASTS_CLEAR_EVENT = 'ruta:toasts-clear';

/** @type {Record<string, number>} */
const delay = { success: 5000, info: 5000, warning: 8000 };
const minLeft = 1000;

const region = () => document.getElementById('ruta-toasts');

/** Where focus was before it entered the region, to return it on dismiss. */
/** @type {Element | null} */
let returnFocus = null;

/** @param {HTMLElement} t */
function dismiss(t) {
  if (t.dataset.leaving != null) return;
  const hadFocus = t.contains(document.activeElement);
  const next = t.nextElementSibling ?? t.previousElementSibling;
  t.dataset.leaving = '';
  setTimeout(() => t.remove(), 200);
  if (!hadFocus) return;
  const to = next?.querySelector('.r-toast-x') ?? (returnFocus?.isConnected ? returnFocus : null);
  if (to instanceof HTMLElement) to.focus();
}

/** @param {Element} t */
function initToast(t) {
  // Setup runs after the toast was added: it may be cleared by now.
  if (!(t instanceof HTMLElement) || !t.isConnected) return;
  const r = region();
  if (r && t.parentElement !== r) r.append(t);
  t.querySelector('.r-toast-x')?.addEventListener('click', () => dismiss(t));
  t.addEventListener('focusin', (e) => {
    if (!r?.contains(/** @type {Node | null} */ (e.relatedTarget))) returnFocus = /** @type {Element | null} */ (e.relatedTarget);
  });
  let left = delay[t.dataset.rutaToast ?? ''];
  if (!left) return;
  let started = 0;
  let timer = 0;
  const start = () => {
    if (timer || t.matches(':hover, :focus-within')) return;
    started = Date.now();
    timer = window.setTimeout(() => dismiss(t), left);
  };
  const pause = () => {
    if (!timer) return;
    clearTimeout(timer);
    timer = 0;
    left = Math.max(minLeft, left - (Date.now() - started));
  };
  t.addEventListener('pointerenter', pause);
  t.addEventListener('focusin', pause);
  t.addEventListener('pointerleave', () => setTimeout(start));
  t.addEventListener('focusout', () => setTimeout(start));
  start();
}

/** @param {Event} e */
function showToast(e) {
  if (!(e instanceof CustomEvent)) return;
  const { tone = 'info', message = '' } = e.detail ?? {};
  const tpl = document.querySelector(`template[data-ruta-toast-template="${CSS.escape(String(tone))}"]`);
  if (!(tpl instanceof HTMLTemplateElement) || !message) return;
  const t = tpl.content.firstElementChild?.cloneNode(true);
  if (!(t instanceof HTMLElement)) return;
  const msg = t.querySelector('.r-toast-msg');
  if (msg) msg.textContent = String(message);
  (region() ?? document.body).append(t);
}

function clearToasts() {
  region()?.querySelectorAll('.r-toast').forEach((t) => t.remove());
}

export function init() {
  onElement('[data-ruta-toast]', initToast);
  document.addEventListener(TOAST_EVENT, showToast);
  document.addEventListener(TOASTS_CLEAR_EVENT, clearToasts);
  // A modal makes everything outside it inert, toasts included: move the
  // region into the open modal and back when it closes.
  document.addEventListener('toggle', (e) => {
    const d = e.target;
    const r = region();
    if (!(d instanceof HTMLDialogElement) || !r) return;
    if (d.open && d.matches(':modal')) d.append(r);
    else if (r.parentElement === d) {
      const outer = [...document.querySelectorAll('dialog[open]')].filter((m) => m.matches(':modal')).pop();
      (outer ?? document.body).append(r);
    }
  }, true);
}
