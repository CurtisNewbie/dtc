'use strict';

// Seam: pure frontend logic exported by internal/static/static/ticket-logic.js.

const test = require('node:test');
const assert = require('node:assert/strict');
const logic = require('../internal/static/static/ticket-logic.js');

test('default list page size is 15 and URL builders emit it', () => {
  assert.equal(logic.DEFAULT_LIST_PAGE_SIZE, 15);
  assert.equal(
    logic.ticketListUrl(logic.TAB_TICKETS, 1, logic.DEFAULT_LIST_PAGE_SIZE, '', [], ''),
    '/ticket/list?page=1&size=15'
  );
  assert.equal(
    logic.ticketListUrl(logic.TAB_DELETED, 1, logic.DEFAULT_LIST_PAGE_SIZE, '', [], ''),
    '/ticket/deleted?page=1&size=15'
  );
  assert.equal(
    logic.homeOptionListUrl(1, logic.DEFAULT_LIST_PAGE_SIZE, ''),
    '/home-option/list?page=1&size=15'
  );
});

test('splitLines handles empty and multiline text', () => {
  assert.deepEqual(logic.splitLines(''), []);
  assert.deepEqual(logic.splitLines('a\nb'), ['a', 'b']);
});

test('lineOps reports removed and added lines with line numbers', () => {
  const ops = logic.lineOps('a\nb', 'a\nc');
  assert.deepEqual(ops, [
    { type: logic.OP_EQ, text: 'a', oldNo: 1, newNo: 1 },
    { type: logic.OP_DEL, text: 'b', oldNo: 2 },
    { type: logic.OP_INS, text: 'c', newNo: 2 }
  ]);
});

test('hunks emits a git-style header with context for a multiline change', () => {
  const oldText = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'].join('\n');
  const newText = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'H', 'i'].join('\n');
  const ops = logic.lineOps(oldText, newText);
  const result = logic.hunks(ops);
  assert.equal(result.length, 1);
  assert.equal(result[0].header, '@@ -5,5 +5,5 @@');
  assert.deepEqual(ops.slice(result[0].start, result[0].end + 1).map((op) => op.text), [
    'e', 'f', 'g', 'h', 'H', 'i'
  ]);
});

test('fieldRows renders single-line fields as one removed and one added line', () => {
  const title = logic.FIELDS.find((field) => field.key === 'title');
  assert.deepEqual(logic.fieldRows(title, 'Old title', 'New title'), [
    { type: logic.OP_DEL, text: 'Old title', oldNo: 1 },
    { type: logic.OP_INS, text: 'New title', newNo: 1 }
  ]);
});

test('fieldRows renders multiline hunks and diffs an emptied field', () => {
  const description = logic.FIELDS.find((field) => field.key === 'description');
  const rows = logic.fieldRows(description, '', 'x');
  assert.deepEqual(rows, [
    { hunk: true, text: '@@ -0,0 +1,1 @@' },
    { type: logic.OP_INS, text: 'x', newNo: 1 }
  ]);
});

test('saveAction routes edit, review, no-change, and pending states', () => {
  assert.equal(logic.saveAction(false, true, false), 'review');
  assert.equal(logic.saveAction(false, false, false), 'noop');
  assert.equal(logic.saveAction(true, true, false), 'save');
  assert.equal(logic.saveAction(true, false, false), 'save');
  assert.equal(logic.saveAction(true, true, true), 'ignore');
  assert.equal(logic.saveAction(true, false, true), 'ignore');
});

test('readyButtonVisible shows only for an editable draft with an offered ready transition outside review', () => {
  assert.equal(logic.readyButtonVisible(true, 'draft', false, ['ready']), true);
  assert.equal(logic.readyButtonVisible(true, 'draft', false, []), false);
  assert.equal(logic.readyButtonVisible(true, 'draft', false, ['done']), false);
  assert.equal(logic.readyButtonVisible(true, 'ready', false, ['ready']), false);
  assert.equal(logic.readyButtonVisible(true, 'done', false, ['ready']), false);
  assert.equal(logic.readyButtonVisible(true, 'draft', true, ['ready']), false);
  assert.equal(logic.readyButtonVisible(false, 'draft', false, ['ready']), false);
  assert.equal(logic.readyButtonVisible(true, 'draft', false, null), false);
});

test('diffToggleVisible shows only for an editable ticket with changes outside review', () => {
  assert.equal(logic.diffToggleVisible(true, true, false), true);
  assert.equal(logic.diffToggleVisible(true, false, false), false);
  assert.equal(logic.diffToggleVisible(false, true, false), false);
  assert.equal(logic.diffToggleVisible(true, true, true), false);
});

test('saveButtonVisible shows only for an editable ticket with changes outside review', () => {
  assert.equal(logic.saveButtonVisible(true, true, false), true);
  assert.equal(logic.saveButtonVisible(true, false, false), false);
  assert.equal(logic.saveButtonVisible(false, true, false), false);
  assert.equal(logic.saveButtonVisible(true, true, true), false);
});

test('fieldsMatch compares Title, Home and Description only', () => {
  const saved = { title: 'Title', home: 'Home', description: 'Description', status: 'draft' };
  assert.equal(logic.fieldsMatch({ title: 'Title', home: 'Home', description: 'Description' }, saved), true);
  assert.equal(logic.fieldsMatch({ title: 'Changed', home: 'Home', description: 'Description' }, saved), false);
  assert.equal(logic.fieldsMatch({ title: 'Title', home: 'Changed', description: 'Description' }, saved), false);
  assert.equal(logic.fieldsMatch({ title: 'Title', home: 'Home', description: 'Changed' }, saved), false);
});

test('statusChangeOutcome closes only when Title, Home and Description match the saved ticket', () => {
  const saved = { title: 'Title', home: 'Home', description: 'Description' };
  assert.equal(logic.statusChangeOutcome({ title: 'Title', home: 'Home', description: 'Description' }, saved), 'close');
  assert.equal(logic.statusChangeOutcome({ title: 'Changed', home: 'Home', description: 'Description' }, saved), 'stay');
  assert.equal(logic.statusChangeOutcome({ title: 'Title', home: 'Changed', description: 'Description' }, saved), 'stay');
  assert.equal(logic.statusChangeOutcome({ title: 'Title', home: 'Home', description: 'Changed' }, saved), 'stay');
});

test('rowActions shows View and Edit on every live row', () => {
  assert.deepEqual(logic.rowActions({ editable: true }, false), ['view', 'edit']);
  assert.deepEqual(logic.rowActions({ editable: false }, false), ['view', 'edit']);
});

test('rowActions offers View and Restore on deleted rows', () => {
  assert.deepEqual(logic.rowActions({ editable: true, restorable: true }, true), ['view', 'restore']);
  assert.deepEqual(logic.rowActions({ editable: false, restorable: true }, true), ['view', 'restore']);
});

test('field descriptors keep Title, Home and Description ordering', () => {
  assert.deepEqual(logic.FIELDS, [
    { key: 'title', label: 'Title', multiline: false },
    { key: 'home', label: 'Home', multiline: false },
    { key: 'description', label: 'Description', multiline: true }
  ]);
});

test('commentPanel hides when there are no comments', () => {
  assert.deepEqual(logic.commentPanel([]), { visible: false, items: [] });
  assert.deepEqual(logic.commentPanel(null), { visible: false, items: [] });
  assert.deepEqual(logic.commentPanel(undefined), { visible: false, items: [] });
});

test('commentPanel keeps server newest-first order, including equal timestamps', () => {
  const newer = new Date(1700000060000).toLocaleString();
  const older = new Date(1700000000000).toLocaleString();
  const panel = logic.commentPanel([
    { content: 'later append', time: 1700000060000 },
    { content: 'earlier append', time: 1700000060000 },
    { content: 'older', time: 1700000000000 }
  ]);
  assert.deepEqual(panel, {
    visible: true,
    items: [
      { time: newer, content: 'later append' },
      { time: newer, content: 'earlier append' },
      { time: older, content: 'older' }
    ]
  });
});

test('commentPanel preserves the order returned by the server', () => {
  const first = new Date(1700000000000).toLocaleString();
  const second = new Date(1700000060000).toLocaleString();
  const panel = logic.commentPanel([
    { content: 'first', time: 1700000000000 },
    { content: 'second', time: 1700000060000 }
  ]);
  assert.deepEqual(panel, {
    visible: true,
    items: [
      { time: first, content: 'first' },
      { time: second, content: 'second' }
    ]
  });
});

test('resolveTheme keeps dark and falls back to light for missing or invalid values', () => {
  assert.equal(logic.resolveTheme('dark'), 'dark');
  assert.equal(logic.resolveTheme('light'), 'light');
  assert.equal(logic.resolveTheme(null), 'light');
  assert.equal(logic.resolveTheme(undefined), 'light');
  assert.equal(logic.resolveTheme(''), 'light');
  assert.equal(logic.resolveTheme('blue'), 'light');
});

test('toggleTheme switches between light and dark', () => {
  assert.equal(logic.toggleTheme('light'), 'dark');
  assert.equal(logic.toggleTheme('dark'), 'light');
});

test('themeLabel names the next action for the current theme', () => {
  assert.equal(logic.themeLabel('light'), 'Dark Mode');
  assert.equal(logic.themeLabel('dark'), 'Light Mode');
});

test('statusTone maps the five statuses and falls back to gray', () => {
  assert.equal(logic.statusTone('draft'), 'gray');
  assert.equal(logic.statusTone('ready'), 'green');
  assert.equal(logic.statusTone('followed'), 'blue');
  assert.equal(logic.statusTone('done'), 'purple');
  assert.equal(logic.statusTone('closed'), 'red');
  assert.equal(logic.statusTone('unknown'), 'gray');
  assert.equal(logic.statusTone(''), 'gray');
  assert.equal(logic.statusTone(null), 'gray');
  assert.equal(logic.statusTone(undefined), 'gray');
});

test('homeOptionSearchKeyword trims input and treats missing values as empty', () => {
  assert.equal(logic.homeOptionSearchKeyword('  DTC  '), 'DTC');
  assert.equal(logic.homeOptionSearchKeyword('   '), '');
  assert.equal(logic.homeOptionSearchKeyword(''), '');
  assert.equal(logic.homeOptionSearchKeyword(null), '');
  assert.equal(logic.homeOptionSearchKeyword(undefined), '');
});

test('homeOptionSearchEligible fires only for a non-empty trimmed keyword', () => {
  assert.equal(logic.homeOptionSearchEligible('dtc'), true);
  assert.equal(logic.homeOptionSearchEligible('  dtc  '), true);
  assert.equal(logic.homeOptionSearchEligible(''), false);
  assert.equal(logic.homeOptionSearchEligible('   '), false);
  assert.equal(logic.homeOptionSearchEligible(null), false);
  assert.equal(logic.homeOptionSearchEligible(undefined), false);
});

test('homeOptionListUrl encodes paging and only includes a trimmed non-empty keyword', () => {
  assert.equal(logic.homeOptionListUrl(1, 20, ''), '/home-option/list?page=1&size=20');
  assert.equal(logic.homeOptionListUrl(1, 20, '   '), '/home-option/list?page=1&size=20');
  assert.equal(logic.homeOptionListUrl(2, 50, '  DTC  '), '/home-option/list?page=2&size=50&q=DTC');
  assert.equal(logic.homeOptionListUrl(1, 20, '100%_\\'), '/home-option/list?page=1&size=20&q=100%25_%5C');
});

test('homeOptionListData normalizes the page payload and keeps entries as an array', () => {
  const entries = [{ id: 'a', name: 'dtc', createdAt: 1, updatedAt: 2 }];
  assert.deepEqual(logic.homeOptionListData({
    page: 2,
    size: 50,
    total: 21,
    maxNameLen: 600,
    homeOptions: entries
  }), {
    page: 2,
    size: 50,
    total: 21,
    maxNameLen: 600,
    homeOptions: entries
  });
  assert.deepEqual(logic.homeOptionListData(null), {
    page: 1,
    size: 0,
    total: 0,
    maxNameLen: 0,
    homeOptions: []
  });
});

test('homeOptionRenameConfirm names the target and consequence', () => {
  const confirm = logic.homeOptionRenameConfirm('dtc', 'portal');
  assert.equal(confirm.title, 'Rename Home Option');
  assert.equal(confirm.okLabel, 'Rename');
  assert.match(confirm.message, /"dtc"/);
  assert.match(confirm.message, /"portal"/);
  assert.match(confirm.message, /existing tickets/i);
});

test('homeOptionDeleteConfirm names the target and permanent consequence', () => {
  const confirm = logic.homeOptionDeleteConfirm('dtc');
  assert.equal(confirm.title, 'Delete Home Option');
  assert.equal(confirm.okLabel, 'Delete');
  assert.match(confirm.message, /"dtc"/);
  assert.match(confirm.message, /permanently/i);
  assert.match(confirm.message, /existing tickets/i);
});

test('homeAutocompleteUrl returns no request for empty trimmed input and one bounded page otherwise', () => {
  assert.equal(logic.homeAutocompleteUrl(''), '');
  assert.equal(logic.homeAutocompleteUrl('   '), '');
  assert.equal(logic.homeAutocompleteUrl(null), '');
  assert.equal(logic.homeAutocompleteUrl(undefined), '');
  assert.equal(logic.homeAutocompleteUrl('  DTC  '), '/home-option/list?page=1&size=10&q=DTC');
  assert.equal(logic.homeAutocompleteUrl('100%_\\'), '/home-option/list?page=1&size=10&q=100%25_%5C');
});

test('homeAutocompleteSuggestions extracts non-empty names in server order', () => {
  assert.deepEqual(logic.homeAutocompleteSuggestions({
    homeOptions: [
      { id: 'b', name: 'portal' },
      { id: 'a', name: 'dtc' }
    ]
  }), ['portal', 'dtc']);
  assert.deepEqual(logic.homeAutocompleteSuggestions({
    homeOptions: [
      { id: 'a', name: '' },
      { id: 'b', name: 'dtc' },
      null
    ]
  }), ['dtc']);
  assert.deepEqual(logic.homeAutocompleteSuggestions(null), []);
  assert.deepEqual(logic.homeAutocompleteSuggestions({}), []);
});

test('homeAutocompleteKeyAction maps keyboard navigation and selection', () => {
  assert.equal(logic.homeAutocompleteKeyAction('ArrowDown', -1, 2), 'next');
  assert.equal(logic.homeAutocompleteKeyAction('ArrowUp', 0, 2), 'prev');
  assert.equal(logic.homeAutocompleteKeyAction('Enter', 0, 2), 'select');
  assert.equal(logic.homeAutocompleteKeyAction('Enter', 1, 2), 'select');
  assert.equal(logic.homeAutocompleteKeyAction('Enter', -1, 2), 'none');
  assert.equal(logic.homeAutocompleteKeyAction('Enter', 2, 2), 'none');
  assert.equal(logic.homeAutocompleteKeyAction('Escape', -1, 2), 'close');
  assert.equal(logic.homeAutocompleteKeyAction('ArrowDown', -1, 0), 'none');
  assert.equal(logic.homeAutocompleteKeyAction('a', 0, 2), 'none');
});

test('homeAutocompleteIndex moves through suggestions with wrap-around', () => {
  assert.equal(logic.homeAutocompleteIndex(-1, 1, 3), 0);
  assert.equal(logic.homeAutocompleteIndex(0, 1, 3), 1);
  assert.equal(logic.homeAutocompleteIndex(2, 1, 3), 0);
  assert.equal(logic.homeAutocompleteIndex(-1, -1, 3), 2);
  assert.equal(logic.homeAutocompleteIndex(0, -1, 3), 2);
  assert.equal(logic.homeAutocompleteIndex(1, 1, 0), -1);
});

test('homeAutocompleteSelected returns the suggestion name only for an active index', () => {
  assert.equal(logic.homeAutocompleteSelected(['portal', 'dtc'], 0), 'portal');
  assert.equal(logic.homeAutocompleteSelected(['portal', 'dtc'], 1), 'dtc');
  assert.equal(logic.homeAutocompleteSelected(['portal', 'dtc'], -1), '');
  assert.equal(logic.homeAutocompleteSelected(['portal', 'dtc'], 2), '');
  assert.equal(logic.homeAutocompleteSelected(null, 0), '');
});

test('autoRefreshEligible limits auto refresh to the Tickets tab on events and open/reconnect', () => {
  assert.equal(logic.TAB_TICKETS, 'tickets');
  assert.equal(logic.TAB_DELETED, 'deleted');
  assert.equal(logic.TAB_HOMES, 'homes');
  assert.equal(logic.TRIGGER_EVENT, 'event');
  assert.equal(logic.TRIGGER_OPEN, 'open');
  assert.equal(logic.autoRefreshEligible(logic.TAB_TICKETS, logic.TRIGGER_EVENT), true);
  assert.equal(logic.autoRefreshEligible(logic.TAB_TICKETS, logic.TRIGGER_OPEN), true);
  assert.equal(logic.autoRefreshEligible(logic.TAB_DELETED, logic.TRIGGER_EVENT), false);
  assert.equal(logic.autoRefreshEligible(logic.TAB_DELETED, logic.TRIGGER_OPEN), false);
  assert.equal(logic.autoRefreshEligible(logic.TAB_HOMES, logic.TRIGGER_EVENT), false);
  assert.equal(logic.autoRefreshEligible(logic.TAB_HOMES, logic.TRIGGER_OPEN), false);
  assert.equal(logic.autoRefreshEligible(logic.TAB_TICKETS, 'unknown'), false);
});

test('refreshErrorVisible keeps background failures silent and manual failures visible', () => {
  assert.equal(logic.refreshErrorVisible(false), true);
  assert.equal(logic.refreshErrorVisible(undefined), true);
  assert.equal(logic.refreshErrorVisible(true), false);
});

test('ticket table columns place Created At between Home and Updated At with labels, fields and cell kinds', () => {
  assert.equal(logic.CELL_KIND_ID, 'id');
  assert.equal(logic.CELL_KIND_TEXT, 'text');
  assert.equal(logic.CELL_KIND_STATUS, 'status');
  assert.equal(logic.CELL_KIND_TIME, 'time');
  assert.equal(logic.CELL_KIND_ACTIONS, 'actions');
  assert.deepEqual(logic.TICKET_TABLE_COLUMNS, [
    { key: 'id', label: 'Record ID', field: 'id', kind: logic.CELL_KIND_ID },
    { key: 'title', label: 'Title', field: 'title', kind: logic.CELL_KIND_TEXT },
    { key: 'status', label: 'Status', field: 'status', kind: logic.CELL_KIND_STATUS },
    { key: 'home', label: 'Home', field: 'home', kind: logic.CELL_KIND_TEXT },
    { key: 'createdAt', label: 'Created At', field: 'createdAt', kind: logic.CELL_KIND_TIME },
    { key: 'updatedAt', label: 'Updated At', field: 'updatedAt', kind: logic.CELL_KIND_TIME },
    { key: 'actions', label: 'Actions', field: null, kind: logic.CELL_KIND_ACTIONS }
  ]);
});

test('ticket table rows map createdAt to the Created At cell for live and deleted rows', () => {
  const ticket = {
    id: 't-1',
    title: 'Title',
    status: 'draft',
    home: 'dtc',
    createdAt: 1700000000000,
    updatedAt: 1700000060000
  };
  const expected = [
    { key: 'id', kind: logic.CELL_KIND_ID, value: 't-1' },
    { key: 'title', kind: logic.CELL_KIND_TEXT, value: 'Title' },
    { key: 'status', kind: logic.CELL_KIND_STATUS, value: 'draft' },
    { key: 'home', kind: logic.CELL_KIND_TEXT, value: 'dtc' },
    { key: 'createdAt', kind: logic.CELL_KIND_TIME, value: 1700000000000 },
    { key: 'updatedAt', kind: logic.CELL_KIND_TIME, value: 1700000060000 },
    { key: 'actions', kind: logic.CELL_KIND_ACTIONS, value: null }
  ];
  assert.deepEqual(logic.ticketTableRow(ticket), expected);
  assert.deepEqual(logic.ticketTableRow(Object.assign({}, ticket, { restorable: true })), expected);
});

test('ticketListUrl sends home only when selected for live and deleted lists', () => {
  assert.equal(
    logic.ticketListUrl('tickets', 2, 20, '  dtc  ', ['ready', 'draft'], ''),
    '/ticket/list?page=2&size=20&q=dtc&status=ready&status=draft'
  );
  assert.equal(
    logic.ticketListUrl('tickets', 3, 20, 'bug', ['ready'], 'dtc'),
    '/ticket/list?page=3&size=20&q=bug&home=dtc&status=ready'
  );
  assert.equal(
    logic.ticketListUrl('deleted', 1, 20, '', [], ''),
    '/ticket/deleted?page=1&size=20'
  );
  assert.equal(
    logic.ticketListUrl('deleted', 2, 20, '', [], 'portal'),
    '/ticket/deleted?page=2&size=20&home=portal'
  );
});

test('ticket filters count a home selection as active and reset clears every filter', () => {
  assert.equal(logic.ticketFiltersActive('', [], ''), false);
  assert.equal(logic.ticketFiltersActive('   ', [], ''), false);
  assert.equal(logic.ticketFiltersActive('dtc', [], ''), true);
  assert.equal(logic.ticketFiltersActive('', ['ready'], ''), true);
  assert.equal(logic.ticketFiltersActive('', [], 'dtc'), true);
  const reset = logic.resetTicketFilters();
  assert.deepEqual(reset, { keyword: '', statuses: [], home: '' });
  assert.equal(logic.ticketFiltersActive(reset.keyword, reset.statuses, reset.home), false);
});

test('ticketSearchPlaceholder switches to title and description when a home is selected', () => {
  assert.equal(logic.ticketSearchPlaceholder(''), 'Search title, home, description');
  assert.equal(logic.ticketSearchPlaceholder(null), 'Search title, home, description');
  assert.equal(logic.ticketSearchPlaceholder('   '), 'Search title, home, description');
  assert.equal(logic.ticketSearchPlaceholder('dtc'), 'Search title, description');
});

test('homeFilterOptions puts All homes first and keeps active Home Option names in response order', () => {
  assert.deepEqual(logic.homeFilterOptions({
    homeOptions: [
      { id: 'b', name: 'portal' },
      { id: 'a', name: 'dtc' }
    ]
  }), [
    { value: '', label: 'All homes' },
    { value: 'portal', label: 'portal' },
    { value: 'dtc', label: 'dtc' }
  ]);
  assert.deepEqual(logic.homeFilterOptions({
    homeOptions: [
      { id: 'a', name: '' },
      null,
      { id: 'b', name: 'dtc' }
    ]
  }), [
    { value: '', label: 'All homes' },
    { value: 'dtc', label: 'dtc' }
  ]);
  assert.deepEqual(logic.homeFilterOptions(null), [
    { value: '', label: 'All homes' }
  ]);
});

test('reconcileHomeFilter clears a selection that disappeared from the options', () => {
  const options = [
    { value: '', label: 'All homes' },
    { value: 'portal', label: 'portal' },
    { value: 'dtc', label: 'dtc' }
  ];
  assert.equal(logic.reconcileHomeFilter('dtc', options), 'dtc');
  assert.equal(logic.reconcileHomeFilter('old', options), '');
  assert.equal(logic.reconcileHomeFilter('', options), '');
  assert.equal(logic.reconcileHomeFilter('dtc', [{ value: '', label: 'All homes' }]), '');
  assert.equal(logic.reconcileHomeFilter(null, options), '');
  assert.equal(logic.reconcileHomeFilter('dtc', null), '');
});

test('backdropCloseEligible accepts only a press and release that both target the dialog element', () => {
  const dialog = { tagName: 'DIALOG' };
  const card = { tagName: 'FORM' };
  const child = { tagName: 'INPUT' };
  assert.equal(logic.backdropCloseEligible(dialog, dialog, dialog), true);
  assert.equal(logic.backdropCloseEligible(child, dialog, dialog), false);
  assert.equal(logic.backdropCloseEligible(dialog, child, dialog), false);
  assert.equal(logic.backdropCloseEligible(card, dialog, dialog), false);
  assert.equal(logic.backdropCloseEligible(dialog, card, dialog), false);
  assert.equal(logic.backdropCloseEligible(null, dialog, dialog), false);
  assert.equal(logic.backdropCloseEligible(dialog, null, dialog), false);
  assert.equal(logic.backdropCloseEligible(null, null, dialog), false);
  assert.equal(logic.backdropCloseEligible(dialog, dialog, null), false);
});

test('ticketImages normalizes metadata, preserves order and skips invalid entries', () => {
  const raw = [
    { id: 'img-1', filename: 'one.png', contentType: 'image/png', size: 12, url: '/ticket/image?id=img-1' },
    null,
    { id: '' },
    { id: 'img-2', filename: 'two.jpg' },
    { id: 'img-3', filename: 'three.gif', contentType: 'image/gif', size: 9, url: '/custom' }
  ];
  assert.deepEqual(logic.ticketImages(raw), [
    { id: 'img-1', filename: 'one.png', contentType: 'image/png', size: 12, url: '/ticket/image?id=img-1' },
    { id: 'img-2', filename: 'two.jpg', contentType: '', size: 0, url: '/ticket/image?id=img-2' },
    { id: 'img-3', filename: 'three.gif', contentType: 'image/gif', size: 9, url: '/custom' }
  ]);
  assert.deepEqual(logic.ticketImages(null), []);
  assert.deepEqual(logic.ticketImages(undefined), []);
  assert.deepEqual(logic.ticketImages({}), []);
});

test('addStagedImage appends in addition order without mutating the input', () => {
  const first = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const second = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const input = [first];
  const added = logic.addStagedImage(input, second);
  assert.deepEqual(added, [first, second]);
  assert.deepEqual(input, [first]);
  assert.deepEqual(logic.addStagedImage(null, second), [second]);
  assert.deepEqual(logic.addStagedImage(input, { id: '' }), [first]);
});

test('removeStagedImage removes one id and preserves remaining order', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const c = { id: 'c', filename: 'c.png', contentType: 'image/png', size: 3, url: '/ticket/image?id=c' };
  assert.deepEqual(logic.removeStagedImage([a, b, c], 'b'), [a, c]);
  assert.deepEqual(logic.removeStagedImage([a, b, c], 'missing'), [a, b, c]);
  assert.deepEqual(logic.removeStagedImage(null, 'a'), []);
});

test('stagedImageIds returns normalized ids in staged order', () => {
  const images = [
    { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' },
    null,
    { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' }
  ];
  assert.deepEqual(logic.stagedImageIds(images), ['b', 'a']);
  assert.deepEqual(logic.stagedImageIds(null), []);
});

test('imageUploadInFlight blocks create save while uploads are pending', () => {
  assert.equal(logic.imageUploadInFlight(0), false);
  assert.equal(logic.imageUploadInFlight(2), true);
  assert.equal(logic.imageUploadInFlight(null), false);
  assert.equal(logic.imageUploadInFlight(undefined), false);
  assert.equal(logic.saveEligible(0, false), true);
  assert.equal(logic.saveEligible(2, false), false);
  assert.equal(logic.saveEligible(null, false), true);
});

test('ticketImagesEqual compares ordered image ids and ignores other metadata', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const aOther = { id: 'a', filename: 'renamed.png', contentType: 'image/jpeg', size: 9, url: '/other' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  assert.equal(logic.ticketImagesEqual([a, b], [aOther, b]), true);
  assert.equal(logic.ticketImagesEqual([a, b], [b, a]), false);
  assert.equal(logic.ticketImagesEqual([a], [a, b]), false);
  assert.equal(logic.ticketImagesEqual([], []), true);
  assert.equal(logic.ticketImagesEqual(null, []), true);
  assert.equal(logic.ticketImagesEqual([a], null), false);
});

test('imageChanges reports removed and added images in their own order', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const c = { id: 'c', filename: 'c.png', contentType: 'image/png', size: 3, url: '/ticket/image?id=c' };
  const d = { id: 'd', filename: 'd.png', contentType: 'image/png', size: 4, url: '/ticket/image?id=d' };
  assert.deepEqual(logic.imageChanges([a, b], [b, c, d]), {
    added: [c, d],
    removed: [a]
  });
  assert.deepEqual(logic.imageChanges([a, b], [a, b]), { added: [], removed: [] });
  assert.deepEqual(logic.imageChanges(null, [a]), { added: [a], removed: [] });
  assert.deepEqual(logic.imageChanges([a], null), { added: [], removed: [a] });
});

test('saveEligible blocks save while image uploads are pending or a save is in flight', () => {
  assert.equal(logic.saveEligible(0, false), true);
  assert.equal(logic.saveEligible(null, false), true);
  assert.equal(logic.saveEligible(undefined, false), true);
  assert.equal(logic.saveEligible(1, false), false);
  assert.equal(logic.saveEligible(3, false), false);
  assert.equal(logic.saveEligible(0, true), false);
});

test('edit image list merges existing and uploaded images in addition order and removes either', () => {
  const existingA = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const existingB = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const uploadedC = { id: 'c', filename: 'c.png', contentType: 'image/png', size: 3, url: '/ticket/image?id=c' };
  const uploadedD = { id: 'd', filename: 'd.png', contentType: 'image/png', size: 4, url: '/ticket/image?id=d' };

  const initial = logic.ticketImages([existingA, existingB]);
  const merged = logic.addStagedImage(logic.addStagedImage(initial, uploadedC), uploadedD);
  assert.deepEqual(logic.stagedImageIds(merged), ['a', 'b', 'c', 'd']);

  const afterRemoveExisting = logic.removeStagedImage(merged, 'a');
  assert.deepEqual(logic.stagedImageIds(afterRemoveExisting), ['b', 'c', 'd']);

  const afterRemoveStaged = logic.removeStagedImage(afterRemoveExisting, 'd');
  assert.deepEqual(logic.stagedImageIds(afterRemoveStaged), ['b', 'c']);
});

test('unsavedEditImages restores ordered metadata from stored images and imageIds', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  assert.deepEqual(logic.unsavedEditImages([a, b], ['b', 'a']), [b, a]);
  assert.deepEqual(logic.unsavedEditImages([a, b], null), [a, b]);
  assert.deepEqual(logic.unsavedEditImages(null, ['a']), [
    { id: 'a', filename: '', contentType: '', size: 0, url: '/ticket/image?id=a' }
  ]);
});

test('unsavedEditImages keeps imageIds order, skips invalid ids and fills missing metadata with a fallback url', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  assert.deepEqual(logic.unsavedEditImages([a], ['b', 'missing', 'a', 'b', '', null]), [
    { id: 'b', filename: '', contentType: '', size: 0, url: '/ticket/image?id=b' },
    { id: 'missing', filename: '', contentType: '', size: 0, url: '/ticket/image?id=missing' },
    a
  ]);
  assert.deepEqual(logic.unsavedEditImages([a, b], []), [a, b]);
});

test('unsavedEditImageData stores ordered imageIds alongside metadata for local unsaved edit restore', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  assert.deepEqual(logic.unsavedEditImageData([b, null, a]), {
    imageIds: ['b', 'a'],
    images: [b, a]
  });
  assert.deepEqual(logic.unsavedEditImageData(null), { imageIds: [], images: [] });
});

test('staged unsaved edit images restore, remove and keep remaining metadata', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const c = { id: 'c', filename: 'c.png', contentType: 'image/png', size: 3, url: '/ticket/image?id=c' };
  const restored = logic.unsavedEditImages([a, b, c], ['c', 'a', 'b']);
  assert.deepEqual(logic.stagedImageIds(restored), ['c', 'a', 'b']);
  const afterRemove = logic.removeStagedImage(restored, 'a');
  assert.deepEqual(logic.unsavedEditImageData(afterRemove), {
    imageIds: ['c', 'b'],
    images: [c, b]
  });
});

test('saveEligible blocks while either uploads or a save request are pending', () => {
  assert.equal(logic.saveEligible(0, false), true);
  assert.equal(logic.saveEligible(null, false), true);
  assert.equal(logic.saveEligible(undefined, false), true);
  assert.equal(logic.saveEligible(1, false), false);
  assert.equal(logic.saveEligible(0, true), false);
  assert.equal(logic.saveEligible(2, true), false);
});

test('newTicketUnsavedEditEligible persists complete fields or an image-only unsaved edit', () => {
  const image = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  assert.equal(logic.newTicketUnsavedEditEligible('Title', 'Description', []), true);
  assert.equal(logic.newTicketUnsavedEditEligible('', '', []), false);
  assert.equal(logic.newTicketUnsavedEditEligible('Title', '', []), false);
  assert.equal(logic.newTicketUnsavedEditEligible('', 'Description', []), false);
  assert.equal(logic.newTicketUnsavedEditEligible('', '', [image]), true);
  assert.equal(logic.newTicketUnsavedEditEligible('Title', '', [image]), true);
  assert.equal(logic.newTicketUnsavedEditEligible('', 'Description', [image]), true);
});

test('clipboardFiles forwards any file item and ignores text items', () => {
  const textFile = { name: 'note.txt', type: 'text/plain' };
  const pngFile = { name: 'shot.png', type: 'image/png' };
  assert.deepEqual(logic.clipboardFiles({
    items: [
      { kind: 'string', getAsFile: () => null },
      { kind: 'file', getAsFile: () => textFile },
      { kind: 'file', getAsFile: () => pngFile }
    ],
    files: [textFile, pngFile]
  }), [textFile, pngFile]);
  assert.deepEqual(logic.clipboardFiles({ items: [{ kind: 'string' }], files: [textFile] }), [textFile]);
  assert.deepEqual(logic.clipboardFiles({ items: [{ kind: 'string' }], files: [] }), []);
  assert.deepEqual(logic.clipboardFiles(null), []);
});

test('imageUrl centralizes the Ticket Image download URL fallback', () => {
  assert.equal(logic.imageUrl('img-1'), '/ticket/image?id=img-1');
});

test('terminalEditError includes TICKET_IMAGE_NOT_FOUND and the other terminal edit error codes', () => {
  for (const code of ['VALIDATION_FAILED', 'TICKET_NOT_FOUND', 'TICKET_READ_ONLY', 'TICKET_IMAGE_NOT_FOUND']) {
    assert.equal(logic.terminalEditError(code), true, code);
  }
  for (const code of ['', 'SOMETHING_ELSE', null, undefined]) {
    assert.equal(logic.terminalEditError(code), false, String(code));
  }
});

test('editResponseApplies matches only the sent editedAt so newer local edits are kept', () => {
  assert.equal(logic.editResponseApplies(100, 100), true);
  assert.equal(logic.editResponseApplies(100, 101), false);
  assert.equal(logic.editResponseApplies(100, null), false);
  assert.equal(logic.editResponseApplies(100, undefined), false);
});

test('editRequestResolvesPending clears pending deletions for ok and terminal responses', () => {
  assert.equal(logic.editRequestResolvesPending({ ok: true, terminal: false }), true);
  assert.equal(logic.editRequestResolvesPending({ ok: false, terminal: true }), true);
  assert.equal(logic.editRequestResolvesPending({ ok: false, terminal: false }), false);
  assert.equal(logic.editRequestResolvesPending(null), false);
});
