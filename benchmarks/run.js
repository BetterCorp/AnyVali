import { isDeepStrictEqual } from "node:util";
import assert from "node:assert/strict";
import { writeFileSync, readFileSync } from "node:fs";
import { cpus } from "node:os";
import { valid, invalid, workloads } from "./workloads.js";
import { exportSchema, importSchema } from "anyvali";

import { addresses, checkouts } from "./inputs.js";
const rows = [];
function consume(result) {
  if (typeof result === "boolean") return Number(result);
  if (!result.success) {
    const issues =
      result.error?.issues ?? result.issues?.issues ?? result.issues;
    return issues.length;
  }
  return result.data.items
    ? result.data.items.at(-1).cents
    : result.data.name.length;
}

const successes = (result) =>
  typeof result === "boolean" ? result : result.success;
function measure(name, task, mode, fn, good, bad, varied) {
  const inputs = [good, bad];
  assert.equal(successes(fn(good)), true, name + " " + task);
  assert.equal(successes(fn(bad)), false, name + " " + task);
  for (const [sample, pattern] of Object.entries({
    valid: [0],
    invalid: [1],
    mixed: [0, 0, 1, 0, 0],
  })) {
    let count = 0;
    const cases = varied ?? [inputs];
    function batch(n) {
      const start = performance.now();
      for (let i = 0; i < n; i++) {
        const pair = cases[i % cases.length];
        const output = fn(pair[pattern[i % pattern.length]]);
        count += varied ? consume(output) : Number(successes(output));
      }
      return performance.now() - start;
    }
    let n = pattern.length * cases.length;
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
  "boolean",
]) {
  console.log(name);
  const start = performance.now();
  const { parse } = await import("./results/" + name + ".mjs");
  const loaded = performance.now();
  const result = parse({ ...valid, extra: true });
  startup.push({
    name,
    importMs: loaded - start,
    firstMs: performance.now() - loaded,
  });
  const flag = ["ajv", "typebox", "manual", "boolean"].includes(name);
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
const parsers = ["native", "imported", "compiled", "ark", "ark-aot", "zod"];
for (const [task, prefix, cases, names] of [
  [
    "address-varied",
    "",
    addresses,
    [...parsers, "valibot", "boolean", "manual", "ajv", "typebox"],
  ],
  ["checkout-varied", "checkout-", checkouts, parsers],
]) {
  const reference = await import("./results/" + prefix + "native.mjs");
  const expected = cases.map(([good]) => reference.parse(good).data);
  for (const name of names) {
    const { parse } = await import("./results/" + prefix + name + ".mjs");
    const flag = ["boolean", "manual", "ajv", "typebox"].includes(name);
    for (const [index, [good, bad]] of cases.entries()) {
      const before = structuredClone([good, bad]);
      const success = parse(good),
        failure = parse(bad);
      assert.equal(successes(success), true, name);
      assert.equal(successes(failure), false, name);
      if (!flag) {
        assert.deepEqual(success.data, expected[index], name);
        assert.ok(consume(failure) > 0, name);
      }
      assert.deepEqual([good, bad], before, name);
    }
    measure(name, task, flag ? "boolean" : "parse", parse, ...cases[0], cases);
  }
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
