import { mkdirSync, readFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { chromium } from "playwright";

if (process.argv.length !== 5) {
  throw new Error("Usage: node render-shots.mjs <panel.png> <manager.png> <output-directory>");
}
const [panelPath, managerPath, out] = process.argv.slice(2).map(path => resolve(path));
mkdirSync(out, { recursive: true });

// Keep the input screenshot's density so a 1x test image is not upscaled.
const shots = [
  { src: panelPath, name: "quick-panel.png", width: 760, height: 520 },
  { src: managerPath, name: "manager.png", width: 1360, height: 860 },
];
const pngSignature = Buffer.from("89504e470d0a1a0a", "hex");

const browser = await chromium.launch({ channel: "chrome" });
try {
  for (const { src, name, width, height } of shots) {
    const png = readFileSync(src);
    if (png.length < 24 || !png.subarray(0, 8).equals(pngSignature)) {
      throw new Error(`Expected a PNG screenshot: ${src}`);
    }
    // PNG stores the IHDR width and height at offsets 16 and 20.
    const scale = png.readUInt32BE(16) / width;
    if (![1, 2].includes(scale) || png.readUInt32BE(20) !== height * scale) {
      throw new Error(`Expected ${width}×${height} at 1x or 2x: ${src}`);
    }
    const page = await browser.newPage({
      viewport: { width: width + 160, height: 1200 },
      deviceScaleFactor: scale,
    });
    await page.setContent(`<!doctype html><meta charset="utf-8"><style>
      html, body { margin: 0; background: transparent; }
      .frame { display: inline-block; padding: 40px 48px 56px; }
      .frame img {
        width: ${width}px; display: block; border-radius: 14px;
        box-shadow: 0 1px 2px rgba(38, 10, 20, .10), 0 14px 34px rgba(38, 10, 20, .16);
        outline: 1px solid rgba(38, 10, 20, .07);
        outline-offset: -1px;
      }
    </style><div class="frame"><img src="data:image/png;base64,${png.toString("base64")}"></div>`);
    await page.locator("img").evaluate(img => img.decode());
    await page.locator(".frame").screenshot({ path: join(out, name), omitBackground: true });
    await page.close();
  }
} finally {
  await browser.close();
}
