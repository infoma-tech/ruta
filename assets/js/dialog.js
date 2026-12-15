// @ts-check
// dialog.js — route dialogs: open on render, navigate to CloseHref on close.
// Only same-origin targets are followed.
import { onElement, sameOriginURL } from './dom.js';

export function init() {
  onElement('dialog[data-ruta-autoshow]', (d) => {
    if (!(d instanceof HTMLDialogElement)) return;
    d.addEventListener('close', () => {
      const url = sameOriginURL(d.dataset.rutaCloseHref ?? '');
      if (url) location.assign(url);
    });
    if (!d.open) d.showModal();
  });
}
