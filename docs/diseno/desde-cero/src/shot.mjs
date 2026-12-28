import { chromium } from '../../../../frontend/node_modules/@playwright/test/index.mjs';
import fs from 'fs'; import path from 'path';
const dir = new URL('../preview', import.meta.url).pathname;
const filt = process.argv[2] || '';
const b = await chromium.launch();
for (const f of fs.readdirSync(dir).filter(f => f.endsWith('.html') && f.includes(filt))) {
  const w = +f.match(/-(\d+)\.html/)[1]; const hh = f.startsWith('S') ? 1500 : (w === 1920 ? 1080 : 768);
  const p = await b.newPage({ viewport: { width: w, height: hh } });
  await p.goto('file://' + path.join(dir, f)); await p.waitForTimeout(700);
  const over = await p.evaluate(() => { const out=[]; for (const e of document.querySelectorAll('body *')) { if (e.scrollWidth > e.clientWidth + 1 && getComputedStyle(e).overflow !== 'visible' && getComputedStyle(e).textOverflow!=='ellipsis' && e.tagName!=='INPUT') out.push(e.tagName+':'+(e.getAttribute('aria-label')||e.textContent.slice(0,30))+' sw'+e.scrollWidth+'>'+e.clientWidth); if (e.scrollHeight > e.clientHeight + 1 && getComputedStyle(e).overflowY === 'hidden' && e.clientHeight>0) out.push('V '+e.tagName+':'+(e.getAttribute('aria-label')||e.textContent.slice(0,30))+' sh'+e.scrollHeight+'>'+e.clientHeight);} return out; });
  if (over.length) console.log(f, over.slice(0,8));
  await p.screenshot({ path: path.join(dir, f.replace('.html', '.png')) }); await p.close();
}
await b.close();
