import { compile } from "./index.js";
import { readFile } from "node:fs/promises";

export function anyvali() {
  return {
    name: "anyvali-form",
    enforce: "pre",
    async load(id) {
      if (!id.endsWith(".anyvali.json?validator")) return;
      const file = id.split("?")[0];
      this.addWatchFile(file);
      return compile(JSON.parse(await readFile(file, "utf8")));
    },
  };
}
