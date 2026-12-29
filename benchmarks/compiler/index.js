// Compile trusted, static 1.1 documents for plain JSON data. Unsupported
// operations must fail at build time, never silently weaken a check.
const ranges = new Map([
  ["int", [Number.MIN_SAFE_INTEGER, Number.MAX_SAFE_INTEGER]],
  ["int64", [Number.MIN_SAFE_INTEGER, Number.MAX_SAFE_INTEGER]],
  ["int32", [-2147483648, 2147483647]],
  ["uint8", [0, 255]],
]);
const quote = JSON.stringify;
function only(value, keys) {
  if (
    !value ||
    typeof value !== "object" ||
    Array.isArray(value) ||
    Object.keys(value).some((key) => !keys.includes(key))
  )
    throw Error("Unsupported AnyVali document");
}

function bounds(node, lower, upper, min, max) {
  const lo = Object.hasOwn(node, lower) ? node[lower] : min;
  const hi = Object.hasOwn(node, upper) ? node[upper] : max;
  if (
    !Number.isSafeInteger(lo) ||
    !Number.isSafeInteger(hi) ||
    lo > hi ||
    lo < min ||
    hi > max
  )
    throw Error("Unsupported bounds");
  return [lo, hi];
}

// Emit only the checks needed for one node. Undefined is the failure
// sentinel, since no supported JSON schema can produce undefined.
function body(node, child, limits) {
  const kind = node.kind;
  if (ranges.has(kind)) {
    only(node, ["kind", "min", "max"]);
    const [min, max] = limits;
    return `if(Number.isInteger(x)&&x>=${min}&&x<=${max})return x;`;
  }
  switch (kind) {
    case "string": {
      only(node, ["kind", "minLength", "maxLength"]);
      const [min, max] = limits;
      return min === 0 && max === Number.MAX_SAFE_INTEGER
        ? 'if(typeof x==="string")return x;'
        : `if(typeof x==="string"&&fits(x,${min},${max}))return x;`;
    }
    case "literal":
      only(node, ["kind", "value"]);
      if (typeof node.value !== "string")
        throw Error("Expected a string literal");
      return `if(x===${quote(node.value)})return x;`;
    case "array": {
      only(node, ["kind", "items"]);
      const item = child(node.items);
      return `if(!Array.isArray(x))return;
        const out=test?true:[];
        for(let i=0;i<x.length;i++){
          const v=${item}(x[i],test);
          if(v===undefined)return;
          if(!test)out.push(v);
        }
        return out;`;
    }
    case "union":
      only(node, ["kind", "variants"]);
      if (!Array.isArray(node.variants) || node.variants.length < 2)
        throw Error("Expected union variants");
      return (
        "return " +
        node.variants.map((v) => child(v) + "(x,test)").join("??") +
        ";"
      );
    case "object": {
      only(node, ["kind", "properties", "required", "unknownKeys"]);
      const keys = Object.keys(node.properties);
      if (
        node.unknownKeys !== "strip" ||
        Array.isArray(node.properties) ||
        !Array.isArray(node.required) ||
        node.required.length !== keys.length ||
        !keys.every((key) => node.required.includes(key))
      )
        throw Error("Expected required strip object");
      const checks = keys.map((key, i) => {
        const validator = child(node.properties[key]);
        return `if(!Object.prototype.hasOwnProperty.call(x,${quote(key)}))return;
          const v${i}=${validator}(x[${quote(key)}],test);
          if(v${i}===undefined)return;`;
      });
      // Computed names keep __proto__ an own data property.
      const fields = keys.map((key, i) => "[" + quote(key) + "]:v" + i);
      return `if(!x||typeof x!=="object"||Array.isArray(x))return;
        ${checks.join("\n")}
        return test?true:{${fields.join(",")}};`;
    }
    default:
      throw Error("Unsupported AnyVali node");
  }
}

// A UTF-16 string of n units has between ceil(n/2) and n code points.
// Scan only ambiguous boundaries, counting lone surrogates as one.
const helpers = `
function fits(s,min,max){
  const n=s.length;
  if(n<min || n>2*max)return false;
  if(n<=max && n>=2*min-1)return true;
  const length=points(s);
  return length>=min && length<=max;
}
function points(s){
  let n=s.length;
  for(let i=0;i<s.length-1;i++){
    const c=s.charCodeAt(i);
    if(c>=55296&&c<=56319){
      const next=s.charCodeAt(i+1);
      if(next>=56320&&next<=57343){n--;i++}
    }
  }
  return n;
}
`;

// The success path allocates no issue objects. Only visit a failing child
// for diagnostics, preserving declaration order and original array indices.
const diagnostics = `
function describe(x){return x===null?"null":Array.isArray(x)?"array":typeof x}
function wrong(issues,path,x,expected){
  const received=describe(x);
  issues.push({code:"invalid_type",message:"Expected "+expected+", received "+received,path,expected,received});
}
function missing(issues,path,key,expected){
  issues.push({code:"required",message:'Required property "'+key+'" is missing',path,expected,received:"undefined"});
}
function stringError(issues,path,x,min,max){
  if(typeof x!=="string")return wrong(issues,path,x,"string");
  const length=points(x), small=length<min, limit=small?min:max;
  issues.push({code:small?"too_small":"too_large",message:"String must have at "+(small?"least ":"most ")+limit+" character(s)",path,expected:String(limit),received:String(length)});
}
function integerError(issues,path,x,kind,lo,hi,min,max){
  if(!Number.isInteger(x)){
    const received=describe(x);
    issues.push({code:"invalid_type",message:"Expected integer, received "+(Number.isFinite(x)?"float":received),path,expected:kind,received});
    return;
  }
  const small=x<min, limit=small?min:max, width=x<lo||x>hi;
  const message=width?"Value "+x+(small?" is below the minimum for ":" is above the maximum for ")+kind:"Number must be "+(small?">= ":"<= ")+limit;
  issues.push({code:small?"too_small":"too_large",message,path,expected:width?kind:String(limit),received:String(x)});
}
`;

function explain(node, children, limits) {
  // Called only for a value already rejected by its reader.
  if (ranges.has(node.kind)) {
    const width = ranges.get(node.kind);

    return `integerError(issues,path,x,${quote(node.kind)},${width},${limits});`;
  }
  switch (node.kind) {
    case "string":
      return `stringError(issues,path,x,${limits});`;
    case "literal":
      return `const expected=${quote(node.value)},received=String(x);
      issues.push({code:"invalid_literal",message:"Expected literal "+expected+", received "+received,path,expected,received});`;
    case "union":
      return `issues.push({code:"invalid_union",message:"Input did not match any variant of the union",path,expected:${quote(node.variants.map((n) => n.kind).join(" | "))},received:describe(x)});`;
    case "array":
      return `if(!Array.isArray(x))return wrong(issues,path,x,"array");
      for(let i=0;i<x.length;i++){
        if(${children[0]}(x[i],true)===undefined)fail${children[0]}(x[i],[...path,i],issues);
      }`;
    case "object":
      return (
        `if(describe(x)!=="object")return wrong(issues,path,x,"object");\n` +
        Object.entries(node.properties)
          .map(([key, field], i) => {
            const k = quote(key),
              reader = children[i];
            return `if(!Object.prototype.hasOwnProperty.call(x,${k}))missing(issues,[...path,${k}],${k},${quote(field.kind)});
          else if(${reader}(x[${k}],true)===undefined)fail${reader}(x[${k}],[...path,${k}],issues);`;
          })
          .join("\n")
      );
  }
}

// Leaf readers are cheap, but replaying the entire object to find failures
// repeats every property lookup. Collect only failed fields in one pass.
function parseFlatObject(node, readers) {
  const keys = Object.keys(node.properties);
  const fields = keys.map((key, i) => "[" + quote(key) + "]:v" + i);
  const checks = keys.map((key, i) => {
    const k = quote(key);
    return `const own${i}=Object.prototype.hasOwnProperty.call(x,${k});
      const v${i}=own${i}?${readers[i]}(x[${k}],false):undefined;`;
  });
  const valid =
    keys.map((_, i) => "v" + i + "!==undefined").join("&&") || "true";
  const failures = keys.map((key, i) => {
    const k = quote(key);
    const kind = quote(node.properties[key].kind);
    return `if(!own${i})missing(issues,[${k}],${k},${kind});
      else if(v${i}===undefined)fail${readers[i]}(x[${k}],[${k}],issues);`;
  });
  return `function safeParse(x){
    if(!x||typeof x!=="object"||Array.isArray(x)){
      const errors=[];
      wrong(errors,[],x,"object");
      return {success:false,issues:errors};
    }
    ${checks.join("\n")}
    if(${valid})return {success:true,data:{${fields.join(",")}}};
    const issues=[];
    ${failures.join("\n")}
    return {success:false,issues};
  }`;
}

function emit(doc, params) {
  let flatParser;
  const cache = new Map(),
    functions = [];
  function visit(node, depth = 1) {
    if (depth > 128) throw Error("Schema too deep for compilation");
    let limits;
    if (node.kind === "string")
      limits = bounds(
        node,
        "minLength",
        "maxLength",
        0,
        Number.MAX_SAFE_INTEGER,
      );
    if (ranges.has(node.kind))
      limits = bounds(node, "min", "max", ...ranges.get(node.kind));
    // For batch builds, parameterise numeric bounds so documents with the
    // same structure can share one factory. Only validated numbers enter p.
    if (params && limits)
      limits = limits.map((n) => "p[" + (params.push(n) - 1) + "]");
    const children = [];
    const code = body(
      node,
      (n) => {
        const reader = visit(n, depth + 1);
        children.push(reader);
        return reader;
      },
      limits,
    );
    if (
      depth === 1 &&
      node.kind === "object" &&
      Object.values(node.properties).every(
        (field) =>
          field.kind === "string" ||
          field.kind === "literal" ||
          ranges.has(field.kind),
      )
    )
      flatParser = parseFlatObject(node, children);
    const diagnostic = explain(node, children, limits);
    // Include diagnostics: int and int64 have the same limits but distinct issues.
    const key = quote([code, diagnostic]);
    if (!cache.has(key)) {
      const name = "read" + cache.size;
      functions.push(`function ${name}(x,test){${code}}
        function fail${name}(x,path,issues){${diagnostic}}`);
      cache.set(key, name);
    }
    return cache.get(key);
  }

  only(doc, [
    "anyvaliVersion",
    "schemaVersion",
    "root",
    "definitions",
    "extensions",
  ]);
  only(doc.definitions, []);
  only(doc.extensions, []);
  if (doc.anyvaliVersion !== "1.0" || doc.schemaVersion !== "1.1")
    throw Error("Unsupported document version");
  const root = visit(doc.root);
  functions.push(
    flatParser ??
      `function safeParse(x){
      const data=${root}(x,false);
      if(data!==undefined)return {success:true,data};
      const issues=[];
      fail${root}(x,[],issues);
      return {success:false,issues};
    }`,
  );
  functions.push(`function isValid(x){return ${root}(x,true)!==undefined}`);
  return functions.join("\n");
}

export function compile(doc) {
  return [helpers, diagnostics, emit(doc), "export {safeParse,isValid};"].join(
    "\n",
  );
}

export function compileMany(docs) {
  const factories = new Map();
  const values = docs.map((doc) => {
    const params = [];
    const code = emit(doc, params);
    if (!factories.has(code)) factories.set(code, "make" + factories.size);
    return factories.get(code) + "(" + quote(params) + ")";
  });
  const definitions = Array.from(
    factories,
    ([code, name]) =>
      `function ${name}(p){${code}\nreturn {safeParse,isValid};}`,
  );
  return [
    helpers,
    diagnostics,
    ...definitions,
    `export const validators=[${values.join(",")}];`,
  ].join("\n");
}
