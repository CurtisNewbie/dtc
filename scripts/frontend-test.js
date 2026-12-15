'use strict';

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

test('diffToggleVisible shows only for an editable ticket with changes outside review', () => {
  assert.equal(logic.diffToggleVisible(true, true, false), true);
  assert.equal(logic.diffToggleVisible(true, false, false), false);
  assert.equal(logic.diffToggleVisible(false, true, false), false);
  assert.equal(logic.diffToggleVisible(true, true, true), false);
});

test('field descriptors keep Title, Home and Description ordering', () => {
  assert.deepEqual(logic.FIELDS, [
    { key: 'title', label: 'Title', multiline: false },
    { key: 'home', label: 'Home', multiline: false },
    { key: 'description', label: 'Description', multiline: true }
  ]);
});
