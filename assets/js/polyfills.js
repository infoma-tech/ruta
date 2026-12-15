// @ts-check
// polyfills.js — fills two platform gaps when the browser lacks them:
// invoker commands (commandfor/command) and <dialog closedby="any">.
import { targetOf } from './dom.js';

/** @type {Record<string, (t: HTMLElement) => void>} */
const commands = {
  'show-modal': (t) => { if (t instanceof HTMLDialogElement && !t.open) t.showModal(); },
  close: (t) => { if (t instanceof HTMLDialogElement && t.open) t.close(); },
  'toggle-popover': (t) => t.togglePopover(),
  'show-popover': (t) => t.showPopover(),
  'hide-popover': (t) => t.hidePopover(),
};

function invokerCommands() {
  if ('command' in HTMLButtonElement.prototype) return;
  document.addEventListener('click', (e) => {
    const b = targetOf(e)?.closest('button[commandfor]');
    if (!(b instanceof HTMLButtonElement) || b.disabled) return;
    const target = document.getElementById(b.getAttribute('commandfor') ?? '');
    const run = commands[b.getAttribute('command') ?? ''];
    if (target && run) run(target);
  });
}

function closedByAny() {
  if ('closedBy' in HTMLDialogElement.prototype) return;
  document.addEventListener('click', (e) => {
    const d = e.target;
    if (!(d instanceof HTMLDialogElement) || !d.open || d.getAttribute('closedby') !== 'any') return;
    const r = d.getBoundingClientRect();
    const inside = e.clientX >= r.left && e.clientX <= r.right && e.clientY >= r.top && e.clientY <= r.bottom;
    if (!inside) d.close();
  });
}

export function init() {
  invokerCommands();
  closedByAny();
}
