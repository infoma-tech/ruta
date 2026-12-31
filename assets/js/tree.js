// @ts-check
// tree.js — Tree: remembers collapsed rows, moves between rows with the arrow
// keys, and turns dragging into events. Moving anything is up to the
// application:
//   ruta:tree-move { id, into }  a Movable row was dropped on a row with
//                                Accepts, or on the top level (into: '')
//   ruta:tree-drag { into }      something else is over a row; preventDefault()
//                                says it can be dropped there
//   ruta:tree-drop { into }      and it was dropped
// Each is sent from the link of the row under the pointer and bubbles.
import { onElement, store, targetOf } from './dom.js';

/** @type {HTMLElement | null} */
let dragged = null; // the link of the row being moved

/** @param {Element} row */
const linkOf = (row) => /** @type {HTMLElement} */ (row.querySelector(':scope > .r-tree-link') ?? row);

/** @param {Element} link */
const toggleOf = (link) => /** @type {HTMLDetailsElement | null} */ (link.parentElement?.querySelector(':scope > .r-tree-toggle') ?? null);

/* ── Collapsed rows ── */

/** @param {Element} toggle */
function keyOf(toggle) {
  const tree = toggle.closest('.r-tree')?.id;
  const id = toggle.parentElement && linkOf(toggle.parentElement).dataset.rutaTreeId;
  return tree && id ? `ruta-tree:${tree}:${id}` : '';
}

/** @param {Element} toggle */
function restore(toggle) {
  const saved = store.get(keyOf(toggle));
  if (!(toggle instanceof HTMLDetailsElement) || !saved) return;
  toggle.open = saved === 'open' || !!toggle.closest('li')?.querySelector(':scope > ul [aria-current]');
}

/* ── Keys ── */

/** @param {KeyboardEvent} e */
function onKey(e) {
  const at = targetOf(e)?.closest('.r-tree-link, .r-tree-toggle > summary');
  const tree = at?.closest('.r-tree');
  if (!at || !tree || e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
  const link = linkOf(/** @type {Element} */ (at.closest('.r-tree-row')));
  const toggle = toggleOf(link);
  const [open, close] = getComputedStyle(tree).direction === 'rtl' ? ['ArrowLeft', 'ArrowRight'] : ['ArrowRight', 'ArrowLeft'];
  if (e.key === open || e.key === close) {
    if (toggle && toggle.open !== (e.key === open)) toggle.querySelector('summary')?.click();
    else if (e.key === close) link.closest('ul:not(.r-tree)')?.parentElement?.querySelector('a')?.focus();
    else return;
  } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    const links = [...tree.querySelectorAll('.r-tree-link')].filter((el) => el.checkVisibility());
    const next = links[links.indexOf(link) + (e.key === 'ArrowDown' ? 1 : -1)];
    if (next instanceof HTMLElement) next.focus();
  } else {
    return;
  }
  e.preventDefault();
}

/* ── Dragging ── */

/**
 * @param {string} type
 * @param {Element} row
 * @param {Record<string, string>} [more]
 */
function send(type, row, more) {
  const link = linkOf(row);
  return link.dispatchEvent(new CustomEvent(type, { bubbles: true, cancelable: true, detail: { ...more, into: link.dataset.rutaTreeId ?? '' } }));
}

/** @param {Element} row */
function canMoveTo(row) {
  const tree = dragged?.closest('.r-tree'), item = dragged?.closest('li');
  if (!tree || !item || row.closest('.r-tree') !== tree) return false;
  if (row.matches('.r-tree-top')) return item.parentElement !== tree;
  const to = row.closest('li');
  return linkOf(row).dataset.rutaTreeAccepts !== undefined && !item.contains(to) && item.parentElement?.closest('li') !== to;
}

/** The row that takes what is being dragged.
 * @param {DragEvent} e */
function dropRow(e) {
  const row = targetOf(e)?.closest('.r-tree-row, .r-tree-top');
  if (!row) return null;
  return (dragged ? canMoveTo(row) : !send('ruta:tree-drag', row)) ? row : null;
}

/** @param {Element | null} row */
function mark(row) {
  for (const el of document.querySelectorAll('.r-tree-drop')) if (el !== row) el.classList.remove('r-tree-drop');
  row?.classList.add('r-tree-drop');
}

/** @param {DragEvent} e */
function onStart(e) {
  const link = targetOf(e)?.closest('.r-tree-link[draggable=true]');
  if (e.defaultPrevented || !(link instanceof HTMLElement) || !e.dataTransfer) return;
  dragged = link;
  const note = document.createElement('div');
  note.className = 'r-tree-note';
  note.textContent = link.querySelector('.r-tree-label')?.textContent ?? '';
  document.body.append(note);
  e.dataTransfer.setDragImage(note, -12, -4);
  // Without the address of the link: dropped elsewhere, it would open there.
  e.dataTransfer.clearData();
  e.dataTransfer.setData('application/x-ruta-tree', link.dataset.rutaTreeId ?? '');
  e.dataTransfer.effectAllowed = 'move';
  setTimeout(() => {
    note.remove();
    // Changing the page at once would end the drag in Chrome.
    const tree = dragged?.closest('.r-tree');
    if (tree && dragged?.closest('ul') !== tree) tree.classList.add('r-tree-moving');
  });
}

function stop() {
  dragged = null;
  mark(null);
  for (const tree of document.querySelectorAll('.r-tree-moving')) tree.classList.remove('r-tree-moving');
}

export function init() {
  onElement('.r-tree-toggle', restore);
  document.addEventListener('click', (e) => {
    const toggle = targetOf(e)?.closest('.r-tree-toggle > summary')?.parentElement;
    const key = toggle && keyOf(toggle);
    // The click changes it after this.
    if (key && toggle instanceof HTMLDetailsElement) store.set(key, toggle.open ? 'closed' : 'open');
  });
  document.addEventListener('keydown', onKey);
  document.addEventListener('dragstart', onStart);
  document.addEventListener('dragover', (e) => {
    const row = dropRow(e);
    mark(row);
    if (row) e.preventDefault();
  });
  document.addEventListener('drop', (e) => {
    const row = dropRow(e);
    if (row) {
      e.preventDefault();
      if (dragged) send('ruta:tree-move', row, { id: dragged.dataset.rutaTreeId ?? '' });
      else send('ruta:tree-drop', row);
    }
    stop();
  });
  document.addEventListener('dragend', stop);
}
