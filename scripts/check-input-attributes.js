'use strict';

const fs = require('fs');

const DISABLING_ATTRS = {
  autocorrect: 'off',
  autocapitalize: 'off',
  spellcheck: 'false',
  autocomplete: 'off'
};
const NON_TEXT_INPUT_TYPES = new Set([
  'file', 'hidden', 'checkbox', 'radio', 'button', 'submit', 'reset', 'range', 'color', 'image'
]);
const VIEW_FIELD_IDS = ['v-status', 'v-title', 'v-home', 'v-description'];

function fail(message) {
  throw new Error(message);
}

function parseAttrs(tagBody) {
  const attrs = {};
  const re = /([^\s=/<>]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>`]+)))?/g;
  let match;
  while ((match = re.exec(tagBody)) !== null) {
    const name = match[1].toLowerCase();
    const value = match[2] ?? match[3] ?? match[4];
    attrs[name] = value === undefined ? '' : value;
  }
  return attrs;
}

function parseFields(html) {
  const markup = html
    .replace(/<style>[\s\S]*?<\/style>/g, '')
    .replace(/<script>[\s\S]*?<\/script>/g, '');
  const fields = [];
  const re = /<(input|textarea)\b([^>]*)>/gi;
  let match;
  while ((match = re.exec(markup)) !== null) {
    const attrs = parseAttrs(match[2]);
    fields.push({ tag: match[1].toLowerCase(), attrs, id: attrs.id || '(no id)' });
  }
  return fields;
}

function label(field) {
  return '<' + field.tag + ' id="' + field.id + '">';
}

function hasAttr(attrs, name) {
  return Object.prototype.hasOwnProperty.call(attrs, name);
}

function assertDisablingAttrs(field, errors) {
  for (const [name, value] of Object.entries(DISABLING_ATTRS)) {
    if (!hasAttr(field.attrs, name)) {
      errors.push(label(field) + ' missing ' + name + '="' + value + '"');
    } else if (field.attrs[name].toLowerCase() !== value) {
      errors.push(label(field) + ' has ' + name + '="' + field.attrs[name] + '", want "' + value + '"');
    }
  }
}

function isEditableText(field) {
  if (hasAttr(field.attrs, 'disabled') || hasAttr(field.attrs, 'readonly')) {
    return false;
  }
  if (field.tag === 'input') {
    const type = (field.attrs.type || 'text').toLowerCase();
    return !NON_TEXT_INPUT_TYPES.has(type);
  }
  return true;
}

function main() {
  const html = fs.readFileSync('internal/static/static/index.htm', 'utf8');
  const fields = parseFields(html);
  const errors = [];

  for (const field of fields) {
    if (isEditableText(field)) {
      assertDisablingAttrs(field, errors);
    }
  }

  for (const id of VIEW_FIELD_IDS) {
    const field = fields.find((f) => f.id === id);
    if (!field) {
      errors.push('missing View Ticket field id="' + id + '"');
      continue;
    }
    assertDisablingAttrs(field, errors);
    if (!hasAttr(field.attrs, 'readonly')) {
      errors.push(label(field) + ' missing readonly');
    }
    if (hasAttr(field.attrs, 'disabled')) {
      errors.push(label(field) + ' must not be disabled');
    }
  }

  if (errors.length > 0) {
    fail('\n  ' + errors.join('\n  '));
  }
}

try {
  main();
} catch (err) {
  console.error('input attribute check failed: ' + err.message);
  process.exit(1);
}
