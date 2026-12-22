// @ts-check
// phone.js — PhoneInput: keep only the national digits, group them by the
// mask while typing (the caret stays after the same digit), reduce pasted
// or autofilled numbers in any form, report an incomplete number after the
// field is left or on submit, and send the full number with the form.
import { onElement } from './dom.js';

/** @param {string} s */
const onlyDigits = (s) => s.replace(/\D/g, '');

/** @param {HTMLElement} root */
function setup(root) {
  const input = root.querySelector('.r-phone-input');
  const field = root.closest('.r-field');
  const error = field?.querySelector(`#${CSS.escape((input?.id || '') + '-phone-err')}`);
  if (!(input instanceof HTMLInputElement) || !(error instanceof HTMLElement)) return;
  const prefix = root.dataset.prefix || '';
  const mask = root.dataset.mask || '';
  const trunk = root.dataset.trunk || '';
  const message = root.dataset.incomplete || '';
  const size = (mask.match(/0/g) || []).length;
  const cc = onlyDigits(prefix);

  /** National digits of whatever was typed, pasted or autofilled. @param {string} raw */
  const national = (raw) => {
    let d = onlyDigits(raw);
    // After the country code a 0 is a digit, and a complete national number
    // (as shown for "+3800…") keeps it; otherwise a leading trunk is dropped.
    if (d.length > size && d.startsWith(cc)) d = d.slice(cc.length);
    else if (trunk && d.length !== size && d.startsWith(trunk)) d = d.slice(trunk.length);
    return d.slice(0, size);
  };

  /** @param {string} digits */
  const format = (digits) => {
    let out = '';
    let i = 0;
    for (const m of mask) {
      if (i >= digits.length) break;
      if (m === '0') out += digits[i++];
      else out += m;
    }
    return out;
  };

  let touched = false;
  const check = () => {
    const n = onlyDigits(input.value).length;
    const incomplete = n > 0 && n < size;
    input.setCustomValidity(incomplete ? message : '');
    const show = touched && incomplete;
    error.hidden = !show;
    const text = error.querySelector('span');
    if (text) text.textContent = show ? message : '';
    if (show) input.setAttribute('aria-invalid', 'true');
    else if (!input.validity.customError) input.removeAttribute('aria-invalid');
  };

  const reformat = () => {
    const caret = input.selectionStart ?? input.value.length;
    const before = national(input.value.slice(0, caret)).length;
    const digits = national(input.value);
    const next = format(digits);
    if (next !== input.value) {
      input.value = next;
      // Put the caret after the same digit it followed.
      let pos = 0;
      for (let seen = 0; pos < next.length && seen < before; pos++) if (/\d/.test(next[pos])) seen++;
      input.setSelectionRange(pos, pos);
    }
    check();
  };

  // A value set from script (a Datastar signal, autofill) is grouped too.
  const native = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value');
  if (native?.get && native.set) {
    const { get, set } = native;
    Object.defineProperty(input, 'value', {
      configurable: true,
      get() { return get.call(this); },
      set(v) { set.call(this, format(national(String(v ?? '')))); check(); },
    });
  }

  input.addEventListener('input', reformat);
  input.addEventListener('blur', () => { touched = input.value !== ''; check(); });
  input.addEventListener('invalid', () => { touched = true; check(); });
  if (input.value) input.value = format(national(input.value));
  check();
}

/**
 * Send the full number ("+380501234567") instead of the grouped digits. One
 * capturing listener serves every form, including fields moved into a form
 * after they were set up.
 * @param {Event} e
 */
function fullNumbers(e) {
  if (!(e instanceof FormDataEvent) || !(e.target instanceof HTMLFormElement)) return;
  for (const root of e.target.querySelectorAll('[data-ruta-phone]')) {
    if (!(root instanceof HTMLElement)) continue;
    const input = root.querySelector('.r-phone-input');
    if (!(input instanceof HTMLInputElement) || !input.name || input.disabled) continue;
    const digits = onlyDigits(input.value);
    const size = ((root.dataset.mask || '').match(/0/g) || []).length;
    if (digits.length === size) e.formData.set(input.name, (root.dataset.prefix || '') + digits);
  }
}

let listening = false;

export function init() {
  if (!listening) {
    document.addEventListener('formdata', fullNumbers, true);
    listening = true;
  }
  onElement('[data-ruta-phone]', (el) => { if (el instanceof HTMLElement) setup(el); });
}
