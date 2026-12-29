import * as a from "anyvali";
import refs from "../spec/corpus/refs/refs.json" with { type: "json" };
import { schema as address } from "./adapters/native.js";
export const valid = { name: "Test User", city: "Durban", postcode: "4001" };
export const invalid = { name: "", city: 123, postcode: "X" };
const item = a.object({
  sku: a.string(),
  quantity: a.int32().min(1),
  cents: a.int64().min(0),
});
const line = (i) => ({
  sku: "SKU-" + i,
  quantity: (i % 5) + 1,
  cents: 1099 + i,
});
const rows = (n) => Array.from({ length: n }, (_, i) => line(i));
const tree = refs.cases.find(
  (c) => c.description === "recursive ref validates a tree structure",
);
const chain = (n) =>
  Array.from({ length: n }).reduce(
    (children) => [{ value: 1, children }],
    [],
  )[0];
export const workloads = [
  [
    "login",
    a.object({ username: a.string(), password: a.string().minLength(8) }),
    { username: "example", password: "synthetic" },
    {},
  ],
  [
    "registration",
    a.object({ address, age: a.uint8(), newsletter: a.optional(a.bool()) }),
    { address: valid, age: 30 },
    { address: invalid, age: -1 },
  ],
  [
    "checkout",
    a.object({ shipping: address, items: a.array(item) }),
    { shipping: valid, items: rows(20) },
    { shipping: invalid, items: [...rows(19), {}] },
  ],
  ["api", a.array(item), rows(250), [...rows(249), {}]],
  [
    "payment",
    a.object({ cents: a.int64(), currency: a.literal("ZAR") }),
    { cents: 10000, currency: "ZAR" },
    { cents: 2 ** 53, currency: "ZAR" },
  ],
  [
    "webhook",
    a.union([
      a.object({ event: a.literal("paid"), id: a.int() }),
      a.object({ event: a.literal("sent"), to: address }),
    ]),
    { event: "sent", to: valid },
    { event: "other" },
  ],
  [
    "csv-10000",
    a.array(a.object({ quantity: a.int32().coerce({ from: "string" }) })),
    rows(10000).map((r) => ({ quantity: String(r.quantity) })),
    Array.from({ length: 10000 }, () => ({ quantity: "bad" })),
  ],
  [
    "config",
    a.object({ port: a.uint16().default(8080) }),
    { extra: true },
    { port: -1 },
  ],
  ["tree", a.importSchema(tree.schema), chain(20), chain(300)],
];
