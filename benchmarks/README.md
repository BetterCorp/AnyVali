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
  Validation failures can have different diagnostics. Ajv, TypeBox and the
  handwritten check return booleans only. Compare those separately. Libraries
  vary in Unicode length semantics, so these numbers apply to this fixture.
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

The private [@anyvali/compiler](compiler) prototype accepts only trusted
portable 1.1 documents with a flat strip-mode object of required strings and
optional length bounds. It generates an ES module with a single-argument
`safeParse` for JSON inputs. The Vite plugin handles explicit
`*.anyvali.json?validator` imports. Unsupported rules fail the build.
Rebuild when PHP changes. Use `importSchema` for dynamic schemas, richer
rules, parse options and full SDK behaviour. The prototype is local to these
benchmarks and has no published API.

## Package budget

Run `npm --prefix ../sdk/js run check:pack` to build an npm tarball, check
the file allowlist and size limits and install it offline into a temporary
consumer. Both JS entry points and their TypeScript declarations must resolve.
The package excludes tests, TypeScript source and maps. Debugging published
code therefore uses the compiled JavaScript.
