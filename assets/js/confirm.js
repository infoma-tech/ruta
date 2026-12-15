// @ts-check
// confirm.js — ConfirmButton: ask in the shared #ruta-confirm dialog, then
// submit. Text goes in with textContent only.
import { targetOf } from './dom.js';

/** @returns {{ host: HTMLDialogElement, question: Element, ok: HTMLButtonElement, cancel: HTMLButtonElement } | null} */
function parts() {
  const host = document.getElementById('ruta-confirm');
  if (!(host instanceof HTMLDialogElement)) return null;
  const question = host.querySelector('#ruta-confirm-q');
  const ok = host.querySelector('[data-ruta-confirm-ok]');
  const cancel = host.querySelector('[data-ruta-confirm-cancel]');
  if (!question || !(ok instanceof HTMLButtonElement) || !(cancel instanceof HTMLButtonElement)) return null;
  return { host, question, ok, cancel };
}

export function init() {
  document.addEventListener('click', (e) => {
    const btn = targetOf(e)?.closest('[data-ruta-confirm]');
    if (!(btn instanceof HTMLButtonElement) || btn.dataset.rutaConfirmed) return;
    const p = parts();
    if (!p) return;
    e.preventDefault();
    e.stopImmediatePropagation();

    p.question.textContent = btn.dataset.rutaConfirm ?? '';
    p.ok.textContent = btn.dataset.rutaConfirmLabel ?? '';
    if (btn.dataset.rutaConfirmCancel) p.cancel.textContent = btn.dataset.rutaConfirmCancel;
    const danger = btn.dataset.rutaConfirmTone === 'danger';
    p.ok.classList.toggle('r-btn-danger', danger);
    p.ok.classList.toggle('r-btn-primary', !danger);

    const controller = new AbortController();
    /** @param {boolean} confirmed */
    const finish = (confirmed) => {
      controller.abort();
      p.host.close();
      if (!confirmed) return;
      btn.dataset.rutaConfirmed = '1';
      if (btn.form && btn.type === 'submit') btn.form.requestSubmit(btn);
      else btn.click();
      delete btn.dataset.rutaConfirmed;
    };
    const { signal } = controller;
    p.ok.addEventListener('click', () => finish(true), { signal });
    p.cancel.addEventListener('click', () => finish(false), { signal });
    p.host.addEventListener('close', () => controller.abort(), { signal });
    p.host.showModal();
    p.cancel.focus();
  }, true);
}
