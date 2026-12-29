import { readFileSync } from "node:fs";
const cases = JSON.parse(readFileSync("cases.json"));
const validators = [];
for (const [name, entry] of Object.entries({
  AnyVali: "imported",
  "AnyVali-AOT": "compiled",
  "AnyVali-isValid": "boolean",
  Zod: "zod",
  ArkType: "ark",
  "ArkType-AOT": "ark-aot",
  Valibot: "valibot",
  Ajv: "ajv",
  TypeBox: "typebox",
})) {
  const { parse } = await import("../results/" + entry + ".mjs");
  validators.push([name, (x) => {
    const result = parse(x);
    return typeof result === "boolean" ? result : result.success;
  }]);
}
for (const [name, validate] of validators) {
  cases.forEach((value, i) => {
    if (validate(value) !== (i % 2 === 0))
      throw Error(name + " failed case " + i);
  });
}
for (let round = 0; round < 6; round++) {
  for (const [name, validate] of validators) {
    for (const mode of ["valid", "invalid", "mixed"]) {
      const samples = cases.filter(
        (_, i) => mode === "mixed" || i % 2 === Number(mode === "invalid"),
      );
      let count = 0;
      const start = process.hrtime.bigint();
      for (let i = 0; i < 5000; i++)
        count += Number(validate(samples[i % samples.length]));
      const elapsed = process.hrtime.bigint() - start;
      if (count !== { valid: 5000, invalid: 0, mixed: 2500 }[mode])
        throw Error(name);
      console.log("ns " + name + " " + mode + " " + elapsed);
    }
  }
  validators.reverse();
}
