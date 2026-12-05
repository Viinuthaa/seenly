import { build } from "esbuild";
import { cp, mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { existsSync } from "node:fs";

const apiUrl = (process.env.SEENLY_API_URL ?? "http://localhost:8080").replace(/\/+$/, "");
const googleClientId = process.env.GOOGLE_CLIENT_ID ?? "";
const watch = process.argv.includes("--watch");

const entries = ["background", "content", "popup"].filter((name) => existsSync(`src/${name}.ts`));

await rm("dist", { recursive: true, force: true });
await mkdir("dist", { recursive: true });

await build({
  entryPoints: entries.map((name) => `src/${name}.ts`),
  outdir: "dist",
  bundle: true,
  format: "iife",
  target: "chrome120",
  minify: !watch,
  sourcemap: watch,
  define: {
    __API_URL__: JSON.stringify(apiUrl),
    __GOOGLE_CLIENT_ID__: JSON.stringify(googleClientId),
  },
  logLevel: "info",
});

const origin = new URL(apiUrl).origin;
const manifest = (await readFile("manifest.template.json", "utf8")).replaceAll("__API_ORIGIN__", origin);
await writeFile("dist/manifest.json", manifest);
await cp("icons", "dist/icons", { recursive: true });

for (const asset of ["popup.html", "popup.css"]) {
  if (existsSync(`src/${asset}`)) await cp(`src/${asset}`, `dist/${asset}`);
}
if (existsSync("fonts")) await cp("fonts", "dist/fonts", { recursive: true });
