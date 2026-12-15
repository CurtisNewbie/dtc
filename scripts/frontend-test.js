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
