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

  it.each([
    [{ kind: "array", items: { kind: "string", extensions: { vendor: { _criticality: "semantic" } } } }, ["root", "items", "extensions", "vendor"]],
    [{ kind: "object", properties: { password: { kind: "string", extensions: { vendor: { _criticality: "semantic" } } } } }, ["root", "properties", "password", "extensions", "vendor"]],
    [{ kind: "tuple", elements: [{ kind: "string", extensions: { vendor: { _criticality: "semantic" } } }] }, ["root", "elements", 0, "extensions", "vendor"]],
    [{ kind: "optional", inner: { kind: "string", extensions: { vendor: { _criticality: "semantic" } } } }, ["root", "inner", "extensions", "vendor"]],
    [{ kind: "record", valueSchema: { kind: "string", extensions: { vendor: { _criticality: "semantic" } } } }, ["root", "valueSchema", "extensions", "vendor"]],
    [{ kind: "union", variants: [{ kind: "string", extensions: { vendor: { _criticality: "semantic" } } }] }, ["root", "variants", 0, "extensions", "vendor"]],
    [{ kind: "intersection", allOf: [{ kind: "string", extensions: { vendor: { _criticality: "semantic" } } }] }, ["root", "allOf", 0, "extensions", "vendor"]],
  ])("reports the schema location of a nested extension", (root, path) => {
    try {
      importSchema({ root } as any);
      expect.fail("Accepted semantic extension");
    } catch (error) {
      expect(error).toBeInstanceOf(ValidationError);
      expect((error as ValidationError).issues[0].path).toEqual(path);
    }
  });

  it("reports definition locations and rejects unused definition contracts", () => {
    for (const root of [{ kind: "ref", ref: "#/definitions/Contract" }, { kind: "string" }]) {
      try {
        importSchema({ root, definitions: { Contract: { kind: "array", items: {
          kind: "string", extensions: { vendor: { _criticality: "semantic" } },
        } } } } as any);
        expect.fail("Accepted definition extension");
      } catch (error) {
        expect(error).toBeInstanceOf(ValidationError);
        expect((error as ValidationError).issues[0].path).toEqual(["definitions", "Contract", "items", "extensions", "vendor"]);
      }
    }
  });
});
