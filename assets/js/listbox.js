// @ts-check
// listbox.js — keyboard movement through role=option elements, shared by
// combobox.js and command.js. Focus stays in the text field; the active
// option is announced through aria-activedescendant.

/**
 * Options that are not hidden themselves or inside a hidden group.
 * @param {Element} list
 * @returns {HTMLElement[]}
 */
export function visibleOptions(list) {
  return [...list.querySelectorAll('[role=option]')].filter(
    /** @returns {o is HTMLElement} */ (o) => o instanceof HTMLElement && !o.closest('[hidden]'),
  );
}

/**
 * @param {Element} list
 * @returns {HTMLElement | null}
 */
export function activeOption(list) {
  const el = list.querySelector('[role=option][data-active]');
  return el instanceof HTMLElement ? el : null;
}

/**
 * Mark opt as active (or clear with null) and point the field at it.
 * @param {HTMLInputElement} input
 * @param {Element} list
 * @param {HTMLElement | null} opt
 */
export function setActive(input, list, opt) {
  for (const o of list.querySelectorAll('[role=option][data-active]')) o.removeAttribute('data-active');
  if (!opt) {
    input.removeAttribute('aria-activedescendant');
    return;
  }
  opt.setAttribute('data-active', '');
  if (opt.id) input.setAttribute('aria-activedescendant', opt.id);
  opt.scrollIntoView({ block: 'nearest' });
}

/**
 * Handle ArrowUp, ArrowDown, Home and End. Returns true if the key moved.
 * @param {KeyboardEvent} e
 * @param {HTMLInputElement} input
 * @param {Element} list
 */
export function moveActive(e, input, list) {
  const opts = visibleOptions(list);
  if (!opts.length) return false;
  const cur = activeOption(list);
  const i = cur ? opts.indexOf(cur) : -1;
  let next;
  switch (e.key) {
    case 'ArrowDown': next = opts[(i + 1) % opts.length]; break;
    case 'ArrowUp': next = opts[i <= 0 ? opts.length - 1 : i - 1]; break;
    case 'Home': if (!e.altKey && e.ctrlKey) next = opts[0]; break;
    case 'End': if (!e.altKey && e.ctrlKey) next = opts[opts.length - 1]; break;
  }
  if (!next) return false;
  e.preventDefault();
  setActive(input, list, next);
  return true;
}

/**
 * Lower-cased text for matching, without combining accents.
 * @param {string} s
 */
export function fold(s) {
  return s.normalize('NFD').replace(/\p{M}/gu, '').toLocaleLowerCase();
}
