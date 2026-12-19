// @ts-check
// command.js — CommandPalette: Ctrl+K / ⌘K toggles it, typing filters,
// arrows move, Enter runs. A command with data-href navigates (same origin
// only); any other command is clicked, so its own handlers run.
import { onElement, sameOriginURL } from './dom.js';
import { activeOption, fold, moveActive, setActive, visibleOptions } from './listbox.js';

/** @param {HTMLDialogElement} dialog */
function setup(dialog) {
  const input = dialog.querySelector('.r-command-input');
  const list = dialog.querySelector('.r-command-list');
  if (!(input instanceof HTMLInputElement) || !list) return;

  const filter = () => {
    const words = fold(input.value).split(/\s+/).filter(Boolean);
    for (const item of list.querySelectorAll('.r-command-item')) {
      if (!(item instanceof HTMLElement)) continue;
      const text = fold(`${item.textContent} ${item.dataset.keywords || ''}`);
      item.hidden = !words.every((w) => text.includes(w));
    }
    for (const g of list.querySelectorAll('.r-command-group')) {
      if (g instanceof HTMLElement) g.hidden = !g.querySelector('.r-command-item:not([hidden])');
    }
    const opts = visibleOptions(list);
    const empty = list.querySelector('.r-option-empty');
    if (empty instanceof HTMLElement) empty.hidden = opts.length > 0;
    setActive(input, list, opts[0] || null);
  };

  /** @param {HTMLElement} item */
  const run = (item) => {
    dialog.close();
    const url = item.dataset.href ? sameOriginURL(item.dataset.href) : null;
    if (url) location.assign(url);
  };

  input.addEventListener('input', filter);
  input.addEventListener('keydown', (e) => {
    if (moveActive(e, input, list)) return;
    if (e.key === 'Enter' && !e.isComposing) {
      const item = activeOption(list);
      if (item) { e.preventDefault(); item.click(); }
    }
  });
  list.addEventListener('click', (e) => {
    const item = e.target instanceof Element ? e.target.closest('.r-command-item') : null;
    if (item instanceof HTMLElement) run(item);
  });
  list.addEventListener('mousemove', (e) => {
    const item = e.target instanceof Element ? e.target.closest('.r-command-item') : null;
    if (item instanceof HTMLElement && item !== activeOption(list)) setActive(input, list, item);
  });
  dialog.addEventListener('close', () => {
    input.value = '';
    filter();
  });
  filter();
}

export function init() {
  onElement('dialog[data-ruta-command]', (el) => { if (el instanceof HTMLDialogElement) setup(el); });
  document.addEventListener('keydown', (e) => {
    if (!(e.ctrlKey || e.metaKey) || e.altKey || e.key.toLowerCase() !== 'k') return;
    const dialog = document.querySelector('dialog[data-ruta-command]');
    if (!(dialog instanceof HTMLDialogElement)) return;
    e.preventDefault();
    if (dialog.open) {
      dialog.close();
    } else {
      dialog.showModal();
      dialog.querySelector('input')?.focus();
    }
  });
}
