// @ts-check
// social.mjs — the 1280×640 social preview card (GitHub Settings → Social
// preview) from the overview screenshot. Run through `make screenshots`.
import { readFile } from 'node:fs/promises';
import { chromium } from 'playwright';

const images = new URL('../../docs/images/', import.meta.url).pathname;
const shot = (await readFile(`${images}overview-light.png`)).toString('base64');

const html = `<!DOCTYPE html>
<html><head><style>
  * { margin: 0; box-sizing: border-box; }
  body { width: 1280px; height: 640px; overflow: hidden; display: grid; grid-template-columns: 500px 1fr;
    font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
    background: hsl(222 57% 39%); color: #fff; }
  .text { padding: 72px 0 72px 72px; display: flex; flex-direction: column; justify-content: center; gap: 28px; }
  h1 { font-size: 96px; letter-spacing: -0.03em; line-height: 1; }
  p { font-size: 30px; line-height: 1.3; color: hsl(221 47% 93%); }
  code { font-family: ui-monospace, "SF Mono", Menlo, monospace; font-size: 19px; white-space: nowrap; color: hsl(224 79% 88%); }
  .shot { align-self: center; margin-left: 24px; width: 980px; border-radius: 14px; overflow: hidden;
    box-shadow: 0 24px 60px hsl(224 30% 8% / 0.45); }
  .shot img { display: block; width: 100%; }
</style></head><body>
  <div class="text">
    <h1>ruta</h1>
    <p>Accessible UI components for Go with templ and Datastar.</p>
    <code>go get github.com/infoma-tech/ruta</code>
  </div>
  <div class="shot"><img src="data:image/png;base64,${shot}" alt=""></div>
</body></html>`;

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1280, height: 640 }, deviceScaleFactor: 1 });
await page.setContent(html);
await page.evaluate(() => document.fonts.ready);
const path = `${images}social-preview.png`;
await page.screenshot({ path });
console.log(path);
await browser.close();
