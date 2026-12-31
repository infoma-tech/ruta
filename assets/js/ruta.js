// @ts-check
// ruta.js — entry point of the ruta runtime. Each module is optional and
// progressive: pages work without it. Applications that need only some
// behaviours can import the modules directly instead of this file.
import * as polyfills from './polyfills.js';
import * as theme from './theme.js';
import * as dialog from './dialog.js';
import * as confirm from './confirm.js';
import * as copy from './copy.js';
import * as toast from './toast.js';
import * as emoji from './emoji.js';
import * as phone from './phone.js';
import * as pin from './pin.js';
import * as table from './table.js';
import * as filter from './filter.js';
import * as reveal from './reveal.js';
import * as menu from './menu.js';
import * as combobox from './combobox.js';
import * as tags from './tags.js';
import * as daterange from './daterange.js';
import * as hint from './hint.js';
import * as command from './command.js';
import * as nav from './nav.js';
import * as tree from './tree.js';

for (const m of [polyfills, theme, dialog, confirm, copy, toast, table, filter, reveal, menu, combobox, tags, emoji, phone, pin, daterange, hint, command, nav, tree]) m.init();
