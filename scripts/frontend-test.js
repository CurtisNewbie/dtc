'use strict';

// Seam: pure frontend logic exported by internal/static/static/ticket-logic.js.

const test = require('node:test');
const assert = require('node:assert/strict');
const logic = require('../internal/static/static/ticket-logic.js');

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
