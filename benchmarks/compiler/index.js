// Experimental JSON-input compiler for flat, required string forms only.
function only(value, keys) {
  if (
    !value ||
    typeof value !== "object" ||
    Array.isArray(value) ||
    Object.keys(value).some((key) => !keys.includes(key))
  ) {
    throw new Error("Unsupported AnyVali form");
  }
}

export function compile(doc) {
  only(doc, [
    "anyvaliVersion",
    "schemaVersion",
    "root",
    "definitions",
    "extensions",
  ]);
  only(doc.definitions, []);
  only(doc.extensions, []);
  const root = doc.root;
  only(root, ["kind", "properties", "required", "unknownKeys"]);
  const keys = Object.keys(root.properties);
  if (
    doc.anyvaliVersion !== "1.0" ||
    doc.schemaVersion !== "1.1" ||
    root.kind !== "object" ||
    root.unknownKeys !== "strip" ||
    Array.isArray(root.properties) ||
    !keys.length ||
    !Array.isArray(root.required) ||
    root.required.length !== keys.length ||
    !keys.every((key) => root.required.includes(key))
  )
    throw new Error("Unsupported AnyVali form");

  const checks = keys.map((key) => {
    const field = root.properties[key];
    only(field, ["kind", "minLength", "maxLength"]);
    const { minLength: min = 0, maxLength: max = Number.MAX_SAFE_INTEGER } =
      field;
    if (
      field.kind !== "string" ||
      !Number.isSafeInteger(min) ||
      min < 0 ||
      !Number.isSafeInteger(max) ||
      max < min
    )
      throw new Error("Unsupported string constraint");
    return "check(" + JSON.stringify(key) + "," + min + "," + max + ");";
  });
  return `
    function describe(x) { return x === null ? "null" : Array.isArray(x) ? "array" : typeof x }
    export function safeParse(input) {
      const issues = [], data = {};
      function invalid(expected, value, path) {
        const received = describe(value);
        issues.push({code:"invalid_type", message:"Expected "+expected+", received "+received, path, expected, received});
      }
      function check(key, min, max) {
        const path = [key];
        if (!Object.hasOwn(input,key)) {
          issues.push({code:"required",message:'Required property "' + key + '" is missing',path,expected:"string",received:"undefined"});
          return;
        }
        const value = input[key];
        if (typeof value !== "string") return invalid("string", value, path);
        const length = Array.from(value).length;
        if (length < min || length > max) {
          const small = length < min, limit = small ? min : max;
          issues.push({code:small?"too_small":"too_large",message:"String must have at " + (small?"least ":"most ") + limit + " character(s)",path,expected:String(limit),received:String(length)});
        }
        Object.defineProperty(data,key,{value,enumerable:true,writable:true,configurable:true});
      }
      if (describe(input) !== "object") invalid("object", input, []);
      else { ${checks.join("\n")} }
      return issues.length ? {success:false,issues} : {success:true,data};
    }
  `;
}
