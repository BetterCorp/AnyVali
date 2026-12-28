import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const dir = mkdtempSync(join(tmpdir(), "anyvali-consumer-"));
try {
  assert.deepEqual(readFileSync("LICENSE"), readFileSync("../../LICENSE"));
  const [pkg] = JSON.parse(
    execFileSync("npm", ["pack", "--json", "--pack-destination", dir]),
  );
  const paths = pkg.files.map((file) => file.path);
  for (const file of paths) {
    assert.match(
      file,
      /^(?:dist\/.+\.(?:js|d\.ts)|README\.md|LICENSE|package\.json)$/,
    );
  }
  for (const file of ["README.md", "LICENSE"]) assert.ok(paths.includes(file));
  console.log(
    pkg.entryCount,
    "files,",
    pkg.size,
    "packed bytes,",
    pkg.unpackedSize,
    "unpacked",
  );
  assert.ok(
    pkg.unpackedSize < 225000 && pkg.size < 55000,
    "Review SDK size budget",
  );
  writeFileSync(join(dir, "package.json"), '{"type":"module","private":true}');
  execFileSync(
    "npm",
    ["install", "--offline", "--ignore-scripts", join(dir, pkg.filename)],
    { cwd: dir },
  );
  writeFileSync(
    join(dir, "consumer.ts"),
    `
    import { string } from "anyvali";
    import { initForm } from "anyvali/forms";
    if (!string().safeParse("test").success || typeof initForm !== "function") throw Error();
  `,
  );
  execFileSync(
    "node",
    [
      "node_modules/typescript/bin/tsc",
      "--ignoreConfig",
      "--module",
      "nodenext",
      "--strict",
      join(dir, "consumer.ts"),
    ],
    { stdio: "inherit" },
  );
  execFileSync("node", [join(dir, "consumer.js")]);
} finally {
  rmSync(dir, { recursive: true, force: true });
}
