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

Run `bash portable/run.sh js python php go csharp` after building the SDKs
you select. Other targets are `java kotlin cpp rust ruby dart`. The scripts
use the SDKs in this checkout and the build outputs produced by
`bash runner.sh ci <sdk>` from the repository root. CI prints a timing in
the Portable address benchmark step for one configuration per SDK.

All runners import [the same PHP-exported document](portable/address.json)
once. A test checks this fixture against the live export. Each runner alternates
a valid address and a short postcode, both with an extra field, and reads
the success flag. It discards one warmup batch and reports the median of
five 10,000-parse batches in ns/parse. These short measurements help track
one SDK over time. Runtime versions, hardware and CI worker load differ
between jobs, so avoid ranking languages from CI output.

## Local comparison sample

Median throughput across three fresh Node 26.12.1 processes on a Xeon W-2295
using the locked dependencies (Zod 4.6.7 and ArkType 3.0.11). Reproduce with
`npm run bundles` and three runs of `node run.js`, saving each JSON report.
These are fixture-specific measurements. Higher throughput is better.

| Varied input | Parser | Valid/s | Invalid/s | 80% valid/s | Gzip bytes |
| --- | --- | ---: | ---: | ---: | ---: |
| Address | AnyVali native | 1,033,953 | 1,279,660 | 1,067,687 | 5,316 |
| Address | AnyVali compiled | 10,635,456 | 4,024,901 | 7,257,134 | 823 |
| Address | Zod | 2,530,060 | 314,518 | 1,145,348 | 22,217 |
| Address | ArkType AOT | 12,506,856 | 2,029,786 | 5,567,420 | 1,654 |
| Checkout | AnyVali native | 51,450 | 53,645 | 52,961 | 6,250 |
| Checkout | AnyVali compiled | 1,002,581 | 482,282 | 827,731 | 1,397 |
| Checkout | Zod | 216,900 | 128,761 | 204,688 | 23,491 |
| Checkout | ArkType AOT | 1,410,930 | 1,090,153 | 1,314,963 | 2,431 |

## Package budget

Run `npm --prefix ../sdk/js run check:pack` to build an npm tarball, check
the file allowlist and size limits and install it offline into a temporary
consumer. Both JS entry points and their TypeScript declarations must resolve.
The package excludes tests, TypeScript source and maps. Debugging published
code therefore uses the compiled JavaScript.
