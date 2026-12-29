import { execFileSync } from "node:child_process";
import { writeFileSync } from "node:fs";
import { exportSchema } from "anyvali";
import { schema as checkout } from "./adapters/checkout-native.js";
import { compile } from "@anyvali/compiler";

const json = execFileSync(
  "php",
  [
    "-r",
    '$schema = require "php/schema.php"; echo $schema->export()->toJson();',
  ],
  { encoding: "utf8" },
);
writeFileSync("address.generated.anyvali.json", json);
writeFileSync("address.generated.js", compile(JSON.parse(json)));

const nested = exportSchema(checkout);
writeFileSync("checkout.generated.anyvali.json", JSON.stringify(nested));
writeFileSync("checkout.generated.js", compile(nested));
