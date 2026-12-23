// @ts-check
// combobox.js — Combobox: filter while typing, pick with mouse or keyboard.
// The list may be replaced by the server (ComboboxList patched by id), so
// it is always looked up again through aria-controls.
import { onElement } from './dom.js';
import { activeOption, fold, moveActive, setActive, visibleOptions } from './listbox.js';

let seq = 0;

/** @param {HTMLInputElement} input */
function listOf(input) {
  const el = document.getElementById(input.getAttribute('aria-controls') || '');
  return el instanceof HTMLElement ? el : null;
}

/**
 * @param {HTMLElement} list
 * @param {HTMLInputElement} input
 */
function open(list, input) {
  list.style.setProperty('position-anchor', input.style.getPropertyValue('anchor-name'));
  if (!list.matches(':popover-open')) list.showPopover();
  input.setAttribute('aria-expanded', 'true');
}

/**
 * @param {HTMLElement | null} list
 * @param {HTMLInputElement} input
 */
function close(list, input) {
  if (list?.matches(':popover-open')) list.hidePopover();
  input.setAttribute('aria-expanded', 'false');
  if (list) setActive(input, list, null);
}

/** @param {Element} root */
function setup(root) {
  const input = root.querySelector('.r-combobox-input');
  const value = root.querySelector('.r-combobox-value');
  if (!(input instanceof HTMLInputElement) || !(value instanceof HTMLInputElement)) return;
  const remote = root.hasAttribute('data-remote');
  input.style.setProperty('anchor-name', `--ruta-combobox-${++seq}`);

  /** @param {string} v */
  const setValue = (v) => {
    if (value.value === v) return;
    value.value = v;
    value.dispatchEvent(new Event('input', { bubbles: true }));
    value.dispatchEvent(new Event('change', { bubbles: true }));
  };

  // Opening a field that already holds a choice shows every option; typing
  // narrows them.
  const filter = (all = false) => {
    const list = listOf(input);
    if (!list) return;
    if (!remote) {
      const q = all ? '' : fold(input.value.trim());
      for (const o of list.querySelectorAll('[role=option]')) {
        if (o instanceof HTMLElement) o.hidden = q !== '' && !fold(o.textContent || '').includes(q);
      }
    }
    const empty = list.querySelector('.r-option-empty');
    if (empty instanceof HTMLElement) empty.hidden = visibleOptions(list).length > 0;
    setActive(input, list, null);
  };

  /** @param {HTMLElement} opt */
  const choose = (opt) => {
    const list = listOf(input);
    if (list) {
      for (const o of list.querySelectorAll('[role=option]')) o.setAttribute('aria-selected', String(o === opt));
    }
    input.value = (opt.textContent || '').trim();
    setValue(opt.dataset.value || '');
    close(list, input);
  };

  // Leaving the field keeps a value only if the text names an option.
  const settle = () => {
    const list = listOf(input);
    const text = fold(input.value.trim());
    if (!value.value && text && list) {
      const hit = [...list.querySelectorAll('[role=option]')].find((o) => fold((o.textContent || '').trim()) === text);
      if (hit instanceof HTMLElement) return choose(hit);
      input.value = '';
    }
    close(list, input);
  };

  // A bound signal changed from outside: show the label of its option.
  root.addEventListener('ruta-combobox-sync', (e) => {
    const v = e instanceof CustomEvent && e.detail != null ? String(e.detail) : '';
    const list = listOf(input);
    let label = '';
    if (list) {
      for (const o of list.querySelectorAll('[role=option]')) {
        const hit = o instanceof HTMLElement && o.dataset.value === v && v !== '';
        o.setAttribute('aria-selected', String(hit));
        if (hit) label = (o.textContent || '').trim();
      }
    }
    value.value = v;
    if (document.activeElement !== input) input.value = label;
  });

  input.addEventListener('input', () => {
    setValue('');
    filter();
    const list = listOf(input);
    if (list) open(list, input);
  });
  const toggle = () => {
    const list = listOf(input);
    if (!list || input.disabled) return;
    if (list.matches(':popover-open')) return close(list, input);
    filter(value.value !== '');
    open(list, input);
  };
  // A second click closes the list, like a native select. While a query is
  // being typed, a click only moves the caret; the chevron still closes.
  input.addEventListener('click', () => {
    const typing = !value.value && input.value.trim() !== '';
    if (typing && listOf(input)?.matches(':popover-open')) return;
    toggle();
  });
  root.querySelector('.r-combobox-icon')?.addEventListener('click', () => {
    input.focus();
    toggle();
  });
  input.addEventListener('keydown', (e) => {
    const list = listOf(input);
    if (!list) return;
    const isOpen = list.matches(':popover-open');
    if ((e.key === 'ArrowDown' || e.key === 'ArrowUp') && !isOpen) {
      e.preventDefault();
      filter(value.value !== '');
      open(list, input);
      return;
    }
    if (isOpen && moveActive(e, input, list)) return;
    if (e.key === 'Enter' && isOpen) {
      const opt = activeOption(list);
      if (opt) { e.preventDefault(); choose(opt); }
    } else if (e.key === 'Escape' && isOpen) {
      e.preventDefault();
      close(list, input);
    }
  });
  root.addEventListener('focusout', (e) => {
    const to = e instanceof FocusEvent ? e.relatedTarget : null;
    if (!(to instanceof Node && root.contains(to))) settle();
  });
  // pointerdown keeps focus in the field, so focusout does not close the
  // list before the click lands on an option or the chevron.
  root.addEventListener('pointerdown', (e) => {
    if (e.target instanceof Element && e.target.closest('.r-combobox-list, .r-combobox-icon')) e.preventDefault();
  });
  root.addEventListener('click', (e) => {
    const opt = e.target instanceof Element ? e.target.closest('[role=option]') : null;
    if (opt instanceof HTMLElement) choose(opt);
  });
  root.addEventListener('mousemove', (e) => {
    const opt = e.target instanceof Element ? e.target.closest('[role=option]') : null;
    const list = listOf(input);
    if (opt instanceof HTMLElement && list && opt !== activeOption(list)) setActive(input, list, opt);
  });
}

export function init() {
  onElement('[data-ruta-combobox]', setup);
  // A server-search response replaces the list: show it again if the user
  // is still typing in its field.
  onElement('.r-combobox-list', (list) => {
    const root = list.closest('[data-ruta-combobox]');
    const input = root?.querySelector('.r-combobox-input');
    if (!(list instanceof HTMLElement) || !(input instanceof HTMLInputElement)) return;
    if (document.activeElement === input && input.value.trim()) open(list, input);
  });
}
