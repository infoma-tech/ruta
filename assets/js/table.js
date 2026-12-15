// @ts-check
// table.js — stacked tables: label cells from the header row and restore the
// table roles that display:block removes.
import { onElement } from './dom.js';

/** @param {Element} table */
function initTable(table) {
  const labels = [...table.querySelectorAll(':scope > thead th')].map((th) => th.textContent?.trim() ?? '');
  table.setAttribute('role', 'table');
  for (const g of table.querySelectorAll(':scope > :is(thead, tbody, tfoot)')) g.setAttribute('role', 'rowgroup');
  for (const tr of table.querySelectorAll(':scope > * > tr')) {
    tr.setAttribute('role', 'row');
    const inHead = tr.parentElement?.tagName === 'THEAD';
    [...tr.children].forEach((cell, i) => {
      const th = cell.tagName === 'TH';
      cell.setAttribute('role', inHead ? 'columnheader' : th ? 'rowheader' : 'cell');
      if (!inHead && !cell.hasAttribute('data-label')) cell.setAttribute('data-label', labels[i] ?? '');
    });
  }
}

export function init() {
  onElement('table.r-table-stack', initTable);
}
