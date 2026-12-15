// @ts-check
// ruta.js — entry point of the ruta runtime. Each module is optional and
// progressive: pages work without it. Applications that need only some
// behaviours can import the modules directly instead of this file.
import * as polyfills from './polyfills.js';
import * as theme from './theme.js';
import * as dialog from './dialog.js';
import * as confirm from './confirm.js';
import * as toast from './toast.js';
import * as table from './table.js';
import * as filter from './filter.js';
import * as reveal from './reveal.js';
import * as menu from './menu.js';

for (const m of [polyfills, theme, dialog, confirm, toast, table, filter, reveal, menu]) m.init();
