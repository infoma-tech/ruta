// @ts-check
// dialog.js — route dialogs open on render and navigate to CloseHref on
// close (same-origin targets only, through the cancelable ruta:navigate). Every dialog starts focus on its first
// field: showModal alone would focus the close button in the header.
import { navigate, onElement, sameOriginURL } from './dom.js';

const FIELD = [
  'input:not([type=hidden]):not(:disabled)',
  'textarea:not(:disabled)',
  'select:not(:disabled)',
  '[role=combobox]:not(:disabled)',
  'button[aria-haspopup]:not(:disabled)',
].join(',');

/** @param {HTMLDialogElement} d */
function focusFirstField(d) {
  if (d.querySelector('[autofocus]')) return;
  // toggle arrives a task after showModal: if a field already has focus,
  // the user is typing there; moving focus would blur it mid-entry.
  const body = d.querySelector('.r-dialog-body');
  if (body && body.contains(document.activeElement)) return;
  const field = body?.querySelector(FIELD);
  if (field instanceof HTMLElement) field.focus();
}

export function init() {
  // toggle does not bubble: listen in the capture phase for every dialog.
  document.addEventListener('toggle', (e) => {
    const d = e.target;
    if (d instanceof HTMLDialogElement && d.classList.contains('r-dialog') && d.open) focusFirstField(d);
  }, true);

  onElement('dialog[data-ruta-autoshow]', (d) => {
    if (!(d instanceof HTMLDialogElement)) return;
    d.addEventListener('close', () => {
      const url = sameOriginURL(d.dataset.rutaCloseHref ?? '');
      if (url) navigate(url);
    });
    if (!d.open) d.showModal();
  });
}
