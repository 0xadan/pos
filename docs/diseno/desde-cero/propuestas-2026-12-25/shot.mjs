// Captura a 1366×768 las láminas de esta carpeta, de a una. Uso: node shot.mjs [filtro]
import { chromium } from '../../../../frontend/node_modules/@playwright/test/index.mjs';
import fs from 'fs'; import path from 'path'; import { fileURLToPath } from 'url';
const dir = path.dirname(fileURLToPath(import.meta.url));
const filt = process.argv[2] || '';
const b = await chromium.launch();
for (const f of fs.readdirSync(dir).filter(f => f.endsWith('.html') && f.includes(filt)).sort()) {
  const p = await b.newPage({ viewport: { width: 1366, height: 768 } });
  await p.goto('file://' + path.join(dir, f)); await p.evaluate(() => document.fonts.ready); await p.waitForTimeout(200);
  const over = await p.evaluate(() => { const out = []; for (const e of document.querySelectorAll('body *')) { const s = getComputedStyle(e);
    if (e.scrollWidth > e.clientWidth + 1 && s.overflow !== 'visible' && s.textOverflow !== 'ellipsis' && e.tagName !== 'INPUT') out.push(e.tagName + ':' + (e.getAttribute('aria-label') || e.textContent.slice(0, 30)) + ' sw' + e.scrollWidth + '>' + e.clientWidth);
    if (e.scrollHeight > e.clientHeight + 1 && s.overflowY === 'hidden' && e.clientHeight > 0) out.push('V ' + e.tagName + ':' + (e.getAttribute('aria-label') || e.textContent.slice(0, 30)) + ' sh' + e.scrollHeight + '>' + e.clientHeight);
    const r = e.getBoundingClientRect(); if (r.width > 0 && (r.right > 1367 || r.bottom > 769) && !e.closest('nav')) out.push('FUERA ' + e.tagName + ':' + e.textContent.slice(0, 30) + ' ' + Math.round(r.right) + 'x' + Math.round(r.bottom)); }
    return out; });
  if (over.length) console.log(f, over.slice(0, 8));
  await p.screenshot({ path: path.join(dir, f.replace('.html', '.png')) }); await p.close();
}
await b.close();
