# AnyVali benchmarks and runnable examples

Start with the PHP [address schema](php/schema.php). The [Vue form](web/main.js)
and [Next.js App Router page](next/app/page.jsx) request that public schema and
use the [same client code](web/validation.js) to validate before submitting.
[PHP](php/index.php) validates every POST again. Only expose rules intended for
the browser. Use synthetic values in the demo. No addresses are stored.

## Set up

From the repository root with Node 24.15+ or 26, npm, PHP 8.3 and Composer 2
(the PHP SDK needs mbstring for multibyte input), run

```sh
npm ci --prefix sdk/js
npm run build --prefix sdk/js
composer dump-autoload --working-dir=sdk/php --no-plugins --no-scripts
cd benchmarks
npm ci
npm test
```

All commands below run in this directory.

| Command | What it runs |
| --- | --- |
| `npm run php` | Schema GET and validation POST on loopback port 18761 |
| `npm run vue` | Vite with Vue, proxying to the PHP process |
| `npm run next` | Next.js, forwarding the same requests to PHP |
| `npm run build` | Export PHP schema and build both Vue variants and Next.js |
| `npm run preview` | Standalone production Vue runtime demo with PHP on http://127.0.0.1:18765 after build |
| `npm run bench` | Vite bundle sweep and Node comparisons |
| `npm run browser` | Production builds and five fresh Chromium contexts per variant |

For development, start PHP in one terminal and a framework in another.
For browser measurements stop those processes first, leave ports 18761–18764
free and run `npx playwright install chromium` once. The harness manages its
own servers. Try submitting empty fields, then enter Test User, Durban, 4001.
The tests also bypass the form to verify that PHP rejects bad requests.

## What to compare

- [Address adapters](adapters) use a shared ASCII workload with an extra field.
  Parse adapters must strip extras and produce the same successful output.
  Validation failures can have different diagnostics. Compiled AnyVali
  `isValid` (labelled `boolean`), Ajv, TypeBox and the
  handwritten check return booleans only. Compare those separately. Libraries
  vary in Unicode length semantics, so these numbers apply to this fixture.
- [Varied inputs](inputs.js) rotate 128 pairs of valid and invalid addresses
  and checkouts with 10–30 items. The runner compares parsed output and
  checks for input mutation before timing. Timed calls read a name length
  or final price on success and the issue count on failure. This includes
  materialising lazy issues where applicable. The original fixed-input
  address loop reads only success. Compare libraries within each workload.
- [Other workloads](workloads.js) compare native and round-tripped AnyVali.
  They include login, registration, checkout, 250 API records, integer money,
  webhook unions, 10,000 CSV rows with coercion, config defaults and a recursive
  tree from the conformance corpus. The invalid tree exceeds the depth limit.
  The runner compares full outputs or ordered issues before timing.
- [Node](run.js) times an already constructed validator on fixed in-memory
  inputs. It warms up by doubling batch sizes, then reports the median and
  range of 15 batch means for valid, invalid and 80% valid inputs.
  A CSV operation is an entire batch. Import and first call are single
  observations in a shared process. Repeat on the same idle host and revision
  before interpreting differences. CI checks correctness without speed gates.
- [Bundles](bundles.js) measure isolated Vite ES modules, raw, gzip and Brotli.
  The scale test varies a single limit on similar forms. Compression benefits
  from repetition and raw code can grow faster than the runtime. Build times
  include bundling and the ArkType plugin where enabled. AnyVali standalone
  generation runs separately before the bundle timer.
- [Browser](browser.js) records time to an enabled submit button, click to
  confirmed response and decoded script bytes per page. These include the
  framework, browser automation and local server costs. Compare the two Vue
  modes to isolate the integration change. Next.js is a separate application.

Machine-readable results are local in `results/node.json`, `results/bundles.json`
and `results/browser.json`. Save these with your commit ID for later comparisons.

## Experimental build-time path

The private [@anyvali/compiler](compiler) accepts trusted portable documents
with schemaVersion 1.1 and no definitions or extensions. Use its generated
ES modules with plain JSON inputs. The Vite plugin handles explicit
`*.anyvali.json?validator` imports.

```js
import { isValid, safeParse } from "./address.generated.anyvali.json?validator";

const address = { name: "Test User", city: "Durban", postcode: "4001" };
console.log(isValid(address));  // boolean only
console.log(safeParse(address)); // stripped data or ordered issues
```

Supported nodes are strip-mode objects with all fields required, arrays,
unions, string literals, strings with code point length bounds and integers
(`int`, `int32`, `int64`, `uint8`) with inclusive integral bounds. Maximum
schema depth is 128 nodes. Inputs with getters, proxies, cycles or custom
prototypes are outside this prototype's scope. Unsupported rules fail the build.
Rebuild when PHP changes. Use `importSchema` for dynamic schemas, richer
rules, parse options and full SDK behaviour.

Use `compile(document)` to emit a module for one validator or
`compileMany(documents)` to emit a module exporting a `validators` array
in document order. The latter shares generated functions across schemas
differing only in bounds. See [the scale sweep](bundles.js). Separate Vite
imports compile individually. The compiler has no published API.

## Cross-language address timings

From this directory, run `bash portable/run.sh js python php go csharp`
or choose any targets below. First build the selected SDKs with
`bash runner.sh ci <sdk>` at the repository root. For JS also run the setup
above through `npm run bench` to build the Vite bundles. The runner needs
Bash 4.4+, Python 3 and the chosen toolchains. It downloads benchmark
dependencies separately from the SDK manifests. C++ needs Valijson headers
or curl, sha256sum and dpkg-deb to fetch and verify the Ubuntu 24.04 headers. Dart needs 3.13+.

| Target | Comparisons |
|---|---|
| js | AnyVali runtime and AOT, Zod, ArkType runtime and AOT, Valibot. Boolean checks include AnyVali isValid, Ajv and TypeBox. |
| python | Pydantic strict models and python-jsonschema |
| php | Opis JSON Schema |
| go | santhosh-tekuri/jsonschema |
| java, kotlin | networknt JSON Schema Validator |
| csharp | JsonSchema.Net |
| rust | AnyVali full parse and is_valid_with_context (AnyVali-isValid), jsonschema is_valid |
| ruby | JSONSchemer |
| cpp | Valijson |
| dart | json_schema |

The [PHP export](portable/address.json) and [JSON Schema](portable/address.schema.json)
describe the same required strings and length bounds. The 20 [ASCII cases](portable/cases.json)
alternate valid and invalid objects, including missing keys, extra keys,
wrong types and boundary lengths. Every adapter checks each decision before
timing. Parsing can also strip keys or construct errors. Boolean checks and
schema validators may skip that work. Only acceptance is compared here.

Each process prepares schemas and native inputs once, reverses library
order each round and reports valid, invalid and 50% valid traffic separately.
The median excludes one warmup and uses five batches of 5,000 calls.
See the Portable address benchmark step and CI job summary for ns/call,
or `results/portable-<sdk>.json` locally for raw batch means including warmup.
Compare within one job. Different machines and JIT warmup can change results,
especially close timings. CI rejects incomplete runs and decision mismatches
without imposing speed thresholds.

### Publishing results

The [December snapshot](portable/1b17746.csv) records the valid, invalid and
mixed medians from the two CI runs linked in the [public report](../docs/benchmarks.md).
For a refresh, capture both complete runs from the same commit, update the
report and snapshot together, and check the written comparisons against the new
numbers. Pin the registry README links to the new report commit. Both sites
render the working tree report. After building both sites, run
`python -m unittest tools.docs.test_publication` at the repository root to
check the SDK timings and operation labels, README paths and internal routes.
Review the local Node and browser figures against their separate JSON outputs.

## Local comparison sample

Median throughput across three fresh Node 26.12.1 processes on a Xeon W-2295
using the locked dependencies (Zod 4.6.7 and ArkType 3.0.11). Reproduce with
`npm run bundles` and three runs of `node run.js`, saving each JSON report.
These are fixture-specific measurements. Higher throughput is better.

| Varied input | Parser | Valid/s | Invalid/s | 80% valid/s | Gzip bytes |
| --- | --- | ---: | ---: | ---: | ---: |
| Address | AnyVali native | 983,266 | 1,238,805 | 1,028,172 | 5,316 |
| Address | AnyVali compiled | 9,849,587 | 5,734,279 | 7,652,373 | 772 |
| Address | Zod | 2,367,166 | 293,034 | 1,029,535 | 22,217 |
| Address | ArkType AOT | 12,277,368 | 1,951,907 | 5,342,868 | 1,654 |
| Checkout | AnyVali native | 52,445 | 52,117 | 50,242 | 6,250 |
| Checkout | AnyVali compiled | 981,212 | 452,921 | 740,236 | 1,397 |
| Checkout | Zod | 203,871 | 121,269 | 193,752 | 23,491 |
| Checkout | ArkType AOT | 1,312,012 | 1,080,526 | 1,250,040 | 2,431 |

## Package budget

Run `npm --prefix ../sdk/js run check:pack` to build an npm tarball, check
the file allowlist and size limits and install it offline into a temporary
consumer. Both JS entry points and their TypeScript declarations must resolve.
The package excludes tests, TypeScript source and maps. Debugging published
code therefore uses the compiled JavaScript.
