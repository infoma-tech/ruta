// @ts-check
// filter.js — FilterBar: submit the GET form as the user types (debounced) or
// changes a control, and put focus back in the field after the reload.
// Empty fields stay out of the URL. Fields without a name (the text of a
// Combobox) do not submit: the Combobox submits when a value is chosen.
import { onElement } from './dom.js';

const KEY = 'ruta-live-focus';

/** @param {HTMLFormElement} form */
function restoreFocus(form) {
  let name = null;
  try {
    name = sessionStorage.getItem(KEY);
    sessionStorage.removeItem(KEY);
  } catch {}
  const el = name ? form.elements.namedItem(name) : null;
  if (!(el instanceof HTMLInputElement)) return;
  el.focus();
  if (el.value && el.type !== 'email' && el.type !== 'number') el.setSelectionRange(el.value.length, el.value.length);
}

/** @param {Element} form */
function initForm(form) {
  if (!(form instanceof HTMLFormElement)) return;
  /** @type {ReturnType<typeof setTimeout> | undefined} */
  let timer;
  form.addEventListener('input', (e) => {
    const field = e.target;
    if (!(field instanceof HTMLInputElement || field instanceof HTMLSelectElement) || !field.name) return;
    clearTimeout(timer);
    const typing = field.matches('input[type=search], input[type=text]');
    timer = setTimeout(() => {
      try { sessionStorage.setItem(KEY, field.name); } catch {}
      form.requestSubmit();
    }, typing ? 350 : 0);
  });
  form.addEventListener('formdata', (e) => {
    const entries = [...e.formData];
    for (const [k] of entries) e.formData.delete(k);
    for (const [k, v] of entries) if (v !== '') e.formData.append(k, v);
  });
  restoreFocus(form);
}

export function init() {
  onElement('form[data-ruta-live]', initForm);
}
