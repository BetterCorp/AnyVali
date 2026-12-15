import { describe, it, expect } from "vitest";
import { importSchema } from "../../src/interchange/importer.js";
import { ValidationError } from "../../src/errors.js";

describe("node extension criticality", () => {
  it("rejects unsupported semantic rules on nested nodes", () => {
    const doc = { anyvaliVersion: "1.0", schemaVersion: "1.1", root: {
      kind: "array", items: { kind: "string", extensions: { vendor: { _criticality: "semantic" } } },
    } };
    expect(() => importSchema(doc as any)).toThrow(ValidationError);
    doc.root.items.extensions.vendor._criticality = "informational";
    expect(importSchema(doc as any).safeParse(["hello"]).success).toBe(true);
  });
});
