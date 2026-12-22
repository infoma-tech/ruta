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
    // Columns are counted with colspan; a cell that spans several columns
    // (an empty state, a total) has no single header, so no label.
    let col = 0;
    for (const cell of tr.children) {
      const th = cell.tagName === 'TH';
      cell.setAttribute('role', inHead ? 'columnheader' : th ? 'rowheader' : 'cell');
      const span = cell instanceof HTMLTableCellElement ? cell.colSpan : 1;
      if (!inHead && !cell.hasAttribute('data-label')) cell.setAttribute('data-label', span === 1 ? labels[col] ?? '' : '');
      col += span;
    }
  }
}

export function init() {
  onElement('table.r-table-stack', initTable);
}
