import { mkdirSync, readFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { chromium } from "playwright";

if (process.argv.length !== 3) {
  throw new Error("Usage: node render-lockup.mjs <output-directory>");
}
const out = resolve(process.argv[2]);
const root = new URL("../../", import.meta.url);
mkdirSync(out, { recursive: true });

const icon = readFileSync(new URL("assets/img/caret.png", root)).toString("base64");
const font = readFileSync(new URL("assets/font/marcellus-v14-latin-regular.woff2", root)).toString("base64");

const html = (ink) => `<!doctype html>
<meta charset="utf-8">
<style>
  @font-face { font-family: "Marcellus"; src: url(data:font/woff2;base64,${font}) format("woff2"); }
  html, body { margin: 0; padding: 0; background: transparent; }
  .lockup { display: inline-flex; align-items: center; gap: 18px; padding: 12px 4px; }
  .lockup img { width: 118px; height: 118px; display: block; }
  .word { font-family: "Marcellus", Georgia, serif; font-size: 62px; line-height: 1; letter-spacing: .005em; color: ${ink}; padding-bottom: 6px; }
</style>
<div class="lockup">
  <img src="data:image/png;base64,${icon}" alt="">
  <span class="word">Linekey</span>
</div>`;

const browser = await chromium.launch({ channel: "chrome" });
try {
  const page = await browser.newPage({ deviceScaleFactor: 3, viewport: { width: 800, height: 300 } });
  for (const [name, ink] of [["light", "#86304F"], ["dark", "#FEE7DD"]]) {
    await page.setContent(html(ink));
    await page.evaluate(async () => { await document.fonts.ready; });
    await page.locator(".lockup").screenshot({
      path: join(out, `linekey-lockup-${name}.png`), omitBackground: true,
    });
  }
} finally {
  await browser.close();
}
