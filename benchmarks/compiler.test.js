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
  const cases = [null, false, 1, "", [], {}, address];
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
    { required: [] },
    { default: {} },
    { kind: "union" },
  ]) {
    assert.throws(() => compile({ ...doc, root: { ...doc.root, ...patch } }));
  }
  for (const patch of [
    { minLength: -1 },
    { pattern: "x" },
    { format: "email" },
    { kind: "int" },
  ]) {
    const copy = structuredClone(doc);
    Object.assign(copy.root.properties.city, patch);
    assert.throws(() => compile(copy));
  }
});
