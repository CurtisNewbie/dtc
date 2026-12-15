'use strict';

const fs = require('fs');

const TONES = ['gray', 'green', 'blue', 'purple', 'red'];
const MIN_CONTRAST = 4.5;

function fail(message) {
  throw new Error(message);
}

function cssBlock(css, selector) {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const match = css.match(new RegExp(escaped + '\\s*\\{([^}]*)\\}'));
  if (!match) {
    fail('missing CSS block ' + selector);
  }
  return match[1];
}

function cssVar(block, name) {
  const match = block.match(new RegExp('--' + name + ':\\s*([^;]+);'));
  if (!match) {
    fail('missing CSS variable --' + name);
  }
  return match[1].trim();
}

function parseHex(value) {
  const match = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(value);
  if (!match) {
    fail('expected hex color, got ' + value);
  }
  const hex = match[1].length === 3
    ? match[1].split('').map((digit) => digit + digit).join('')
    : match[1];
  return [0, 2, 4].map((offset) => parseInt(hex.slice(offset, offset + 2), 16) / 255);
}

function luminance(value) {
  const channels = parseHex(value).map((channel) =>
    channel <= 0.03928 ? channel / 12.92 : Math.pow((channel + 0.055) / 1.055, 2.4));
  return 0.2126 * channels[0] + 0.7152 * channels[1] + 0.0722 * channels[2];
}

function contrastRatio(first, second) {
  const a = luminance(first);
  const b = luminance(second);
  return (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
}

function main() {
  const html = fs.readFileSync('internal/static/static/index.htm', 'utf8');
  const style = html.match(/<style>([\s\S]*?)<\/style>/);
  if (!style) {
    fail('missing <style> block in index.htm');
  }
  const css = style[1];
  const themes = [
    { name: 'light', selector: ':root' },
    { name: 'dark', selector: ':root[data-theme="dark"]' }
  ];
  let failed = false;
  for (const theme of themes) {
    const block = cssBlock(css, theme.selector);
    for (const tone of TONES) {
      const prefix = 'status-' + tone;
      const bg = cssVar(block, prefix + '-bg');
      const text = cssVar(block, prefix + '-text');
      parseHex(cssVar(block, prefix + '-border'));
      const ratio = contrastRatio(bg, text);
      if (ratio < MIN_CONTRAST) {
        console.error(theme.name + ' ' + tone + ' text contrast ' + ratio.toFixed(2) + ':1 is below ' + MIN_CONTRAST + ':1');
        failed = true;
      }
    }
  }
  if (failed) {
    process.exit(1);
  }
}

try {
  main();
} catch (err) {
  console.error('status tone check failed: ' + err.message);
  process.exit(1);
}
