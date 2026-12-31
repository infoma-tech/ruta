// @ts-check
// shoot.mjs — screenshots of the running showcase for the README, in the
// light and dark theme. Run through `make screenshots`.
import { mkdir } from 'node:fs/promises';
import { chromium } from 'playwright';

const base = process.env.SHOWCASE_URL || 'http://localhost:7331';
const out = new URL('../../docs/images/', import.meta.url).pathname;

/**
 * @typedef {import('playwright').Page} Page
 * @typedef {{ name: string, path?: string, section?: string, before?: (page: Page) => Promise<void>, full?: boolean }} Shot
 */

/** @type {Shot[]} */
const shots = [
  { name: 'overview', full: true },
  { name: 'split-view', path: '/requests?open=1' },
  { name: 'forms', section: '#forms' },
  { name: 'pickers', section: '#pickers', before: async (page) => {
    const input = page.locator('#pickers .r-combobox-input').first();
    await input.click();
    await page.waitForTimeout(200);
  } },
  { name: 'tree', section: '#navigation .r-card' },
  { name: 'tables', section: '#tables' },
  { name: 'feedback', section: '#feedback' },
  { name: 'dialog', before: async (page) => {
    await page.locator('[commandfor="new-tariff"]').first().click();
    await page.locator('#new-tariff[open]').waitFor();
    await page.waitForTimeout(300);
  } },
  { name: 'command-palette', before: async (page) => {
    await page.keyboard.press('Control+k');
    await page.locator('dialog[open]').waitFor();
    await page.keyboard.type('tar');
    await page.waitForTimeout(300);
  } },
];

await mkdir(out, { recursive: true });
const browser = await chromium.launch();
for (const scheme of /** @type {const} */ (['light', 'dark'])) {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 800 },
    deviceScaleFactor: 2,
    colorScheme: scheme,
    reducedMotion: 'reduce',
  });
  for (const shot of shots) {
    const page = await context.newPage();
    await page.goto(new URL(shot.path ?? '/', base).href);
    await page.evaluate(() => document.fonts.ready);
    if (shot.section) await page.locator(shot.section).scrollIntoViewIfNeeded();
    if (shot.before) await shot.before(page);
    const path = `${out}${shot.name}-${scheme}.png`;
    if (shot.section) {
      const box = await page.locator(shot.section).boundingBox();
      if (!box) throw new Error(`${shot.section} is not visible`);
      const pad = 24;
      await page.screenshot({ path, clip: { x: box.x - pad, y: box.y - pad, width: box.width + 2 * pad, height: Math.min(box.height, 720) + 2 * pad } });
    } else {
      await page.screenshot({ path });
    }
    console.log(path);
    await page.close();
  }
  await context.close();
}
await browser.close();
