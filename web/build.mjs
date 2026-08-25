import { mkdir, readFile, writeFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";

const root = resolve(".");
const dist = resolve(root, "dist");
await mkdir(dist, { recursive: true });
const app = await readFile(resolve(root, "src/app.js"), "utf8");
const styles = await readFile(resolve(root, "src/styles/theme.css"), "utf8");
const html = `<!doctype html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <meta name="theme-color" content="#14120f" />
    <title>Roastcraft / 烘焙工艺工作台</title>
    <style>${styles}</style>
  </head>
  <body>
    <div id="app"></div>
    <script type="module">${app}</script>
  </body>
</html>`;
await writeFile(resolve(dist, "index.html"), html);
await writeFile(resolve(dist, "app.js"), app);
console.log(`built ${html.length} bytes to ${dist}`);
