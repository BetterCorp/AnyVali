import { readFileSync } from "node:fs";
import { importSchema } from "../../sdk/js/dist/index.js";
const schema = importSchema(JSON.parse(readFileSync("address.json")));
const good = { name: "User", city: "Durban", postcode: "4001", extra: true };
const bad = { ...good, postcode: "X" };
if (!schema.safeParse(good).success || schema.safeParse(bad).success)
  throw Error("Unexpected result");
for (let j = 0; j < 6; j++) {
  let count = 0;
  const start = process.hrtime.bigint();
  for (let i = 0; i < 10000; i++)
    count += Number(schema.safeParse(i % 2 ? bad : good).success);
  const elapsed = process.hrtime.bigint() - start;
  if (count !== 5000) throw Error("Unexpected count");
  console.log("ns " + elapsed);
}
