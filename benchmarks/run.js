import { isDeepStrictEqual } from "node:util";
import assert from "node:assert/strict";
import { writeFileSync, readFileSync } from "node:fs";
import { cpus } from "node:os";
import { valid, invalid, workloads } from "./workloads.js";
import { exportSchema, importSchema } from "anyvali";

const rows = [];
const successes = (result) =>
  typeof result === "boolean" ? result : result.success;
function measure(name, task, mode, fn, good, bad) {
  const inputs = [good, bad];
  assert.equal(successes(fn(good)), true, name + " " + task);
  assert.equal(successes(fn(bad)), false, name + " " + task);
  for (const [sample, pattern] of Object.entries({
    valid: [0],
    invalid: [1],
    mixed: [0, 0, 1, 0, 0],
  })) {
    let count = 0;
    function batch(n) {
      const start = performance.now();
      for (let i = 0; i < n; i++)
        count += Number(successes(fn(inputs[pattern[i % pattern.length]])));
      return performance.now() - start;
    }
    let n = pattern.length;
    while (n < 100000 && batch(n) < 3) n *= 2;
    const samples = Array.from(
      { length: 15 },
      () => (batch(n) * 1000) / n,
    ).sort((a, b) => a - b);
    rows.push({
      name,
      task,
      mode,
      sample,
      n,
      medianUs: samples[7],
      minUs: samples[0],
      maxUs: samples.at(-1),
      opsPerSecond: Math.round(1e6 / samples[7]),
      count,
    });
  }
}
const startup = [];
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
  const start = performance.now();
  console.log(name);
  const { parse } = await import("./results/" + name + ".mjs");
  const loaded = performance.now();
  const result = parse({ ...valid, extra: true });
  startup.push({
    name,
    importMs: loaded - start,
    firstMs: performance.now() - loaded,
  });
  const flag = ["ajv", "typebox", "manual"].includes(name);
  if (!flag) assert.deepEqual(result.data, valid, name);
  for (const x of [
    {},
    null,
    [],
    { ...valid, name: "X" },
    { ...valid, postcode: "1".repeat(13) },
  ])
    assert.equal(successes(parse(x)), false, name);
  measure(
    name,
    "address",
    flag ? "boolean" : "parse",
    parse,
    { ...valid, extra: true },
    invalid,
  );
}
for (const [task, schema, good, bad] of workloads) {
  console.log(task);
  const imported = importSchema(exportSchema(schema));
  for (const x of [good, bad])
    assert.ok(
      isDeepStrictEqual(imported.safeParse(x), schema.safeParse(x)),
      task + " interchange differs",
    );
  for (const [name, s] of [
    ["native", schema],
    ["imported", imported],
  ])
    measure(name, task, "parse", (x) => s.safeParse(x), good, bad);
}
const lock = JSON.parse(readFileSync("package-lock.json"));
const versions = Object.fromEntries(
  Object.keys(lock.packages[""].devDependencies).map((name) => [
    name,
    lock.packages["node_modules/" + name].version ?? "local",
  ]),
);
writeFileSync(
  "results/node.json",
  JSON.stringify(
    { node: process.version, cpu: cpus()[0].model, versions, startup, rows },
    null,
    2,
  ),
);
console.table(
  rows
    .filter((r) => r.sample === "valid")
    .map(({ name, task, mode, opsPerSecond }) => ({
      name,
      task,
      mode,
      opsPerSecond,
    })),
);
