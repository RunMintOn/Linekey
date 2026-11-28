import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { chromium } from "playwright";
import { marked } from "marked";

if (process.argv.length !== 3) {
  throw new Error("Usage: node render-preview.mjs <output-directory>");
}
const out = resolve(process.argv[2]);
const root = new URL("../../", import.meta.url);
mkdirSync(out, { recursive: true });

const css = (dark) => `
  :root {
    --bg: ${dark ? "#0d1117" : "#ffffff"};
    --fg: ${dark ? "#e6edf3" : "#1f2328"};
    --line: ${dark ? "#3d444d" : "#d1d9e0"};
    --code: ${dark ? "#151b23" : "#f6f8fa"};
    --link: ${dark ? "#4493f8" : "#0969da"};
  }
  html { background: var(--bg); }
  body {
    box-sizing: border-box;
    max-width: 1012px;
    margin: 0 auto;
    padding: 40px 32px 64px;
    background: var(--bg);
    color: var(--fg);
    font: 16px/1.5 -apple-system, BlinkMacSystemFont, "Segoe UI", "Noto Sans", Helvetica, Arial, sans-serif;
    word-wrap: break-word;
  }
  p, blockquote, ul, ol, dl, table, pre, details { margin: 0 0 16px; }
  h1, h2 { padding-bottom: .3em; border-bottom: 1px solid var(--line); }
  h1 { font-size: 2em; margin: 0 0 16px; }
  h2 { font-size: 1.5em; margin: 24px 0 16px; }
  h3 { font-size: 1.25em; margin: 24px 0 16px; }
  a { color: var(--link); text-decoration: none; }
  a:hover { text-decoration: underline; }
  strong { font-weight: 600; }
  code { padding: .2em .4em; font-size: 85%; background: var(--code); border-radius: 6px; font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, monospace; }
  pre { padding: 16px; overflow: auto; background: var(--code); border-radius: 6px; }
  pre code { padding: 0; background: none; }
  table { border-collapse: collapse; display: block; width: max-content; max-width: 100%; overflow: auto; }
  th, td { padding: 6px 13px; border: 1px solid var(--line); vertical-align: top; }
  tr:nth-child(2n) td { background: ${dark ? "#151b23" : "#f6f8fa"}; }
  hr { height: .25em; padding: 0; margin: 24px 0; background: var(--line); border: 0; }
  img { max-width: 100%; box-sizing: content-box; }
  ul { padding-left: 2em; }
  li + li { margin-top: .25em; }
  p[align="center"] img { margin: 0 2px; }
`;

const docs = [
  ["README.md", "en"],
  ["README.zh-CN.md", "zh"],
];
const browser = await chromium.launch({ channel: "chrome" });
try {
  for (const [file, slug] of docs) {
    const body = marked.parse(readFileSync(new URL(file, root), "utf8"), { gfm: true });
    for (const theme of ["light", "dark"]) {
      const name = join(out, `preview-${slug}-${theme}`);
      writeFileSync(
        `${name}.html`,
        `<!doctype html><html><head><meta charset="utf-8"><base href="${root.href}"><style>${css(theme === "dark")}</style></head><body>${body}</body></html>`,
      );
      const page = await browser.newPage({ viewport: { width: 1100, height: 1200 }, colorScheme: theme });
      await page.goto(pathToFileURL(`${name}.html`).href);
      const broken = await page.evaluate(async () => {
        await document.fonts.ready;
        return [...document.images].filter(img => !img.naturalWidth).map(img => img.currentSrc || img.src);
      });
      if (broken.length) throw new Error(`${file} (${theme}) failed to load: ${broken.join(", ")}`);
      await page.screenshot({ path: `${name}.png`, fullPage: true });
      await page.close();
    }
  }
} finally {
  await browser.close();
}
