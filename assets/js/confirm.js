// @ts-check
// confirm.js — ask in the shared #ruta-confirm dialog before an action:
// a ConfirmButton click, a form submit (Confirm.FormAttrs) or turning a switch
// off (Confirm.OffAttrs) — or from script, with the ruta:confirm event.
// Text goes in with textContent only.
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

/** @type {WeakMap<HTMLButtonElement, string>} */
const defaultCancel = new WeakMap();

/**
 * Ask the question and call done with the answer. Returns false when the page
 * has no ConfirmHost, so the caller lets the action through.
 * @param {{ question?: string, label?: string, cancel?: string, tone?: string }} q
 * @param {(confirmed: boolean) => void} done
 */
function ask(q, done) {
  const p = parts();
  if (!p) return false;
  if (!defaultCancel.has(p.cancel)) defaultCancel.set(p.cancel, p.cancel.textContent ?? '');
  p.question.textContent = q.question ?? '';
  p.ok.textContent = q.label ?? '';
  p.cancel.textContent = q.cancel || defaultCancel.get(p.cancel) || '';
  const danger = q.tone === 'danger';
  p.ok.classList.toggle('r-btn-danger', danger);
  p.ok.classList.toggle('r-btn-primary', !danger);

  const controller = new AbortController();
  const { signal } = controller;
  let answered = false;
  /** @param {boolean} confirmed */
  const finish = (confirmed) => {
    if (answered) return;
    answered = true;
    controller.abort();
    if (p.host.open) p.host.close();
    done(confirmed);
  };
  p.ok.addEventListener('click', () => finish(true), { signal });
  p.cancel.addEventListener('click', () => finish(false), { signal });
  p.host.addEventListener('close', () => finish(false), { signal });
  p.host.showModal();
  p.cancel.focus();
  return true;
}

/** @param {DOMStringMap} d @param {string} key */
const question = (d, key) => ({
  question: d[key],
  label: d[key + 'Label'],
  cancel: d[key + 'Cancel'],
  tone: d[key + 'Tone'],
});

/** Event a script dispatches on document to ask; detail.answer gets the result. */
export const CONFIRM_EVENT = 'ruta:confirm';

export function init() {
  document.addEventListener(CONFIRM_EVENT, (e) => {
    if (!(e instanceof CustomEvent)) return;
    /** @type {{ question?: string, label?: string, cancel?: string, tone?: string, answer?: (confirmed: boolean) => void }} */
    const d = e.detail ?? {};
    const answer = typeof d.answer === 'function' ? d.answer : () => {};
    if (!ask(d, answer)) answer(window.confirm(d.question ?? ''));
  });

  document.addEventListener('click', (e) => {
    const btn = targetOf(e)?.closest('[data-ruta-confirm]');
    if (!(btn instanceof HTMLButtonElement) || btn.dataset.rutaConfirmed) return;
    const asked = ask(question(btn.dataset, 'rutaConfirm'), (confirmed) => {
      if (!confirmed) return;
      btn.dataset.rutaConfirmed = '1';
      if (btn.form && btn.type === 'submit') btn.form.requestSubmit(btn);
      else btn.click();
      delete btn.dataset.rutaConfirmed;
    });
    if (!asked) return;
    e.preventDefault();
    e.stopImmediatePropagation();
  }, true);

  // A form that asks before it submits, whichever button or key sent it. The
  // submitter goes along, so its name and value stay part of the form data.
  document.addEventListener('submit', (e) => {
    const form = e.target;
    if (!(form instanceof HTMLFormElement) || !form.dataset.rutaConfirm) return;
    if (form.dataset.rutaConfirmed) { delete form.dataset.rutaConfirmed; return; }
    const submitter = e instanceof SubmitEvent && e.submitter?.closest('form') === form ? e.submitter : null;
    if (submitter?.hasAttribute('data-ruta-confirm')) return;
    const asked = ask(question(form.dataset, 'rutaConfirm'), (confirmed) => {
      if (!confirmed) return;
      form.dataset.rutaConfirmed = '1';
      form.requestSubmit(submitter instanceof HTMLButtonElement || submitter instanceof HTMLInputElement ? submitter : null);
    });
    if (!asked) return;
    e.preventDefault();
    e.stopImmediatePropagation();
  }, true);

  // A switch or checkbox that asks before it is turned off. Until the answer
  // it stays on; on Confirm it turns off and the change event goes out again.
  document.addEventListener('change', (e) => {
    const box = e.target;
    if (!(box instanceof HTMLInputElement) || !box.dataset.rutaConfirmOff || box.checked) return;
    if (box.dataset.rutaConfirmed) { delete box.dataset.rutaConfirmed; return; }
    const asked = ask(question(box.dataset, 'rutaConfirmOff'), (confirmed) => {
      if (!confirmed) return;
      box.checked = false;
      box.dataset.rutaConfirmed = '1';
      box.dispatchEvent(new Event('input', { bubbles: true }));
      box.dispatchEvent(new Event('change', { bubbles: true }));
    });
    if (!asked) return;
    box.checked = true;
    e.stopImmediatePropagation();
  }, true);
}
