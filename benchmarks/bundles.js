import { build } from "vite";
import { precompile } from "@ark/aot/unplugin";
import { gzipSync, brotliCompressSync } from "node:zlib";
import { mkdirSync, writeFileSync } from "node:fs";
import { compile } from "@anyvali/compiler";
import doc from "./address.generated.anyvali.json" with { type: "json" };

mkdirSync("results", { recursive: true });
const rows = [];
async function measure(name, entry, count = 1) {
  const start = performance.now();
  const result = await build({
    configFile: false,
    publicDir: false,
    logLevel: "error",
    plugins: name === "ark-aot" ? [precompile.vite()] : [],
    build: {
      write: false,
      rolldownOptions: { output: { minify: true } },
      minify: true,
      lib: { entry, formats: ["es"], fileName: "validator" },
    },
  });
  const buildMs = performance.now() - start;
  const chunks = [result]
    .flat()
    .flatMap((item) => item.output)
    .filter((x) => x.type === "chunk");
  if (chunks.length !== 1) throw Error("Expected one validator chunk");
  const code = chunks[0].code;
  rows.push({
    name,
    count,
    bytes: Buffer.byteLength(code),
    gzip: gzipSync(code).length,
    brotli: brotliCompressSync(code).length,
    buildMs,
  });
  if (count === 1) writeFileSync("results/" + name + ".mjs", code);
}
for (const name of [
  "native",
  "imported",
  "compiled",
  "ark",
  "ark-aot",
  "zod",
  "valibot",
  "ajv",
  "typebox",
  "manual",
]) {
  await measure(
    name,
    "adapters/" + (name === "ark-aot" ? "ark" : name) + ".js",
  );
}
for (const count of [10, 50, 100, 500]) {
  const docs = Array.from({ length: count }, (_, i) => {
    const d = structuredClone(doc);
    d.root.properties.name.maxLength += i;
    return d;
  });
  const entry = "results/scale.js";
  writeFileSync(
    entry,
    'import {importSchema} from "anyvali"; export const validators=' +
      JSON.stringify(docs) +
      ".map(d=>importSchema(d))",
  );
  await measure("imported", entry, count);
  writeFileSync(
    entry,
    "export const validators=[" +
      docs
        .map(
          (d) =>
            "(()=>{" +
            compile(d).replace("export function", "function") +
            ";return safeParse})()",
        )
        .join(",") +
      "]",
  );
  await measure("compiled", entry, count);
}
console.table(rows);
writeFileSync("results/bundles.json", JSON.stringify(rows, null, 2));
