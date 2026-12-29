import { test } from "node:test";
import assert from "node:assert/strict";
import { importSchema } from "anyvali";
import { compile } from "@anyvali/compiler";
import doc from "./address.generated.anyvali.json" with { type: "json" };
import { safeParse } from "./address.generated.js";

test("PHP address results match JS including ordered issues", () => {
  const schema = importSchema(doc);
  const address = {
    name: "Test User",
    city: "Durban",
    postcode: "4001",
    extra: true,
  };
  const cases = [
    null,
    false,
    1,
    "",
    [],
    {},
    address,
    { name: "🎁", city: 3 },
    { name: "a", city: "b", postcode: null },
    Object.assign(Object.create({ name: "inherited" }), { city: "City" }),
  ];
  for (const key of doc.root.required) {
    const { minLength, maxLength } = doc.root.properties[key];
    for (const n of [minLength - 1, minLength, maxLength, maxLength + 1])
      cases.push({ ...address, [key]: "🎁".repeat(n) });
    for (const value of [false, [], null, {}, 1])
      cases.push({ ...address, [key]: value });
    const missing = { ...address };
    delete missing[key];
    cases.push(missing);
  }
  for (const input of cases)
    assert.deepEqual(safeParse(input), schema.safeParse(input));
});
test("unsupported behaviour fails the build", () => {
  for (const patch of [
    { unknownKeys: "allow" },
    { unknownKeys: "reject" },
    { required: [] },
    { default: {} },
  ]) {
    assert.throws(
      () => compile({ ...doc, root: { ...doc.root, ...patch } }),
      "default" in patch
        ? /Unsupported AnyVali document/
        : /Expected required strip object/,
    );
  }
  for (const patch of [
    { minLength: -1 },
    { pattern: "x" },
    { format: "email" },
    { kind: "int" },
  ]) {
    const copy = structuredClone(doc);
    Object.assign(copy.root.properties.city, patch);
    assert.throws(
      () => compile(copy),
      "minLength" in patch
        ? /Unsupported bounds/
        : /Unsupported AnyVali document/,
    );
  }
});

import { compileMany } from "@anyvali/compiler";
import { exportSchema } from "anyvali";
import { addresses, checkouts } from "./inputs.js";
import { workloads } from "./workloads.js";
import * as compiled from "./checkout.generated.js";
import checkoutDoc from "./checkout.generated.anyvali.json" with { type: "json" };

async function load(code) {
  return import(
    "data:text/javascript;base64," + Buffer.from(code).toString("base64")
  );
}
function compare(schema, validator, inputs) {
  for (const input of inputs) {
    const original = structuredClone(input);
    const expected = schema.safeParse(input);
    assert.deepEqual(validator.safeParse(input), expected);
    assert.equal(validator.isValid(input), expected.success);
    assert.deepEqual(input, original);
  }
}

test("nested arrays, numeric constraints, union choices and issue ordering", async () => {
  const data = {
    shipping: {},
    items: [
      null,
      { sku: false, quantity: 0, cents: -1 },
      { sku: "a", quantity: 2 ** 31, cents: 1.5 },
    ],
  };
  const inputs = [
    ...checkouts.flat(),
    data,
    { ...data, items: null },
    {},
    [],
    null,
  ];
  compare(importSchema(checkoutDoc), compiled, inputs);
  for (const [name, schema, good, bad] of workloads) {
    if (!["checkout", "api", "payment", "webhook"].includes(name)) continue;
    const d = exportSchema(schema);
    const examples = [
      good,
      bad,
      null,
      {},
      [],
      { event: "paid", id: 2 },
      { event: "paid", id: 0.1 },
      { currency: "USD", cents: 0 },
    ];
    compare(schema, await load(compile(d)), examples);
    const { validators } = await load(compileMany([d, d]));
    for (const v of validators) compare(schema, v, examples);
  }
});

test("factory sharing preserves different bounds and Unicode code points", async () => {
  const forms = [1, 2, 3, 4, 5].map((minLength) => {
    const form = structuredClone(doc);
    Object.assign(form.root.properties.name, {
      minLength,
      maxLength: minLength,
    });
    return form;
  });
  const code = compileMany(forms);
  assert.equal(code.match(/function make\d+\(/g).length, 1);
  const { validators } = await load(code);
  for (const [i, d] of forms.entries()) {
    const schema = importSchema(d);
    const inputs = [
      ...addresses.flat(),
      ...["🎁", "🎁a", "\ud800", "\udc00a", "a🎁🎁", "", "🎁🎁🎁🎁🎁"].map(
        (name) => ({ ...addresses[0][0], name }),
      ),
    ];
    compare(schema, validators[i], inputs);
    compare(schema, await load(compile(d)), inputs);
  }
});
test("computed property keys are data and inherited fields do not satisfy required fields", async () => {
  const keys = ["__proto__", "constructor", 'x"\n\\y', "toString", "0"];
  const d = structuredClone(doc);
  d.root.properties = Object.fromEntries(
    keys.map((k) => [k, { kind: "string" }]),
  );
  d.root.required = keys;
  const input = Object.fromEntries(keys.map((k) => [k, "text"]));
  const validator = await load(compile(d));
  compare(importSchema(d), validator, [input, {}]);
  assert.equal(
    Object.getPrototypeOf(validator.safeParse(input).data),
    Object.prototype,
  );
  assert.equal(validator.isValid(Object.create(input)), false);
});
test("rejects unsupported descendants and excessive nesting", () => {
  for (const patch of [
    { min: null },
    { coerce: ["string->int"] },
    { max: 2 ** 40 },
    { kind: "float64" },
  ]) {
    const d = structuredClone(checkoutDoc);
    Object.assign(d.root.properties.items.items.properties.quantity, patch);
    const reason =
      "kind" in patch
        ? /Unsupported AnyVali node/
        : "coerce" in patch
          ? /Unsupported AnyVali document/
          : /Unsupported bounds/;
    assert.throws(() => compile(d), reason);
    assert.throws(() => compileMany([doc, d]), reason);
  }
  const deep = structuredClone(doc);
  for (let i = 0; i < 130; i++) deep.root = { kind: "array", items: deep.root };
  assert.throws(() => compile(deep), /too deep/);
});

import portableDoc from "./portable/address.json" with { type: "json" };
test("portable fixture matches the current PHP export", () => {
  assert.deepEqual(doc, portableDoc);
});
