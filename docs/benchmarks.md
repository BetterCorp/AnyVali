# Validation benchmarks

A customer types a postcode into a Vue form. PHP has already defined the rule. AnyVali exports it once so the browser can flag a mistake immediately and the server can check the submission again. A service written in another supported language can import that same document.

**The trade-off depends on the work.** Pydantic and networknt led the mixed Python and Kotlin tests. AnyVali led the Dart comparison. In Rust, simply asking whether an address is valid cost much less than building a parsed value. If your application stays in one language, a specialist library may be the better fit. If rules cross boundaries, consider how you will keep them consistent when a constraint changes.

## Reading the results {#method}

**Lower is better in the SDK tables.** All SDK timings are median nanoseconds per call. Compare rows within a language and within one run. Mixed traffic alternates valid and invalid addresses. Valid and invalid batches are timed separately, so a mixed median is not an average of the other columns.

- **Parse** builds a value or reports issues. **Model** builds a typed model. **Validate** evaluates a schema and may produce errors. **Boolean** asks only for acceptance. Libraries differ in how much work they do before returning.
- **AOT** means generated ahead of time. AnyVali AOT and the JavaScript boolean check use an experimental compiler for a subset of schema features. The ordinary AnyVali JavaScript row uses the SDK API to import the schema at runtime.
- **Runs A and B** are separate jobs for the same revision. Each SDK checks all 20 cases, warms up once, then times five batches of 5,000 calls per input mix. Library order reverses each round. Schema setup and input decoding are excluded.
- **Scope** is one small ASCII address form with three required strings, length limits, extra keys, missing fields and wrong types. All implementations agreed on acceptance. This does not establish equivalent output, errors, Unicode behavior or support for every schema feature.

Measured 29 December 2026 on Linux CI workers at [revision 1b17746](https://github.com/BetterCorp/AnyVali/tree/1b17746cf1a0ca643e00659c064c9705b488f732/benchmarks/portable). See [run A](https://github.com/BetterCorp/AnyVali/actions/runs/52502219366) and [run B](https://github.com/BetterCorp/AnyVali/actions/runs/52502208977). Machine load and runtime warmup vary. These results cannot rank programming languages.

## Production dependencies and package size {#footprint}

Eight of the eleven SDKs require no third-party packages. The **direct** column excludes platform libraries, PHP extensions and development tools. Sizes are local Linux x86-64 measurements from 29 December 2026, rounded to KiB (1,024 bytes). Use each row as a baseline for that distribution format. A source tree, a compressed package and a linked program have different contents.

| SDK | Direct | What the application uses | Measured payload | Size (KiB) |
| --- | ---: | --- | --- | ---: |
| JavaScript / TypeScript | 0 | Native APIs, including the forms entry point | npm archive / unpacked | 32.6 / 147.0 |
| Python | 0 | Standard library | Wheel / unpacked | 42.4 / 118.5 |
| PHP | 0 | mbstring for length and case, ctype and filter for address and format checks | SDK source | 119.2 |
| Go | 0 | Standard library | Non-test Go source | 116.6 |
| Java | 0 | JDK and built-in SDK JSON parser | JAR | 92.7 |
| C# | 0 | .NET including System.Text.Json | NuGet archive / unpacked | 39.5 / 94.6 |
| Ruby | 0 | Standard libraries for JSON, dates, IP addresses and URIs | Library source | 67.5 |
| Dart / Flutter | 0 | Dart SDK including dart:convert | Library source | 93.8 |
| Kotlin | 1 | kotlinx-serialization-json for document interchange | SDK JAR | 151.3 |
| C++ | 1 | nlohmann/json for JSON values and interchange | AnyVali headers | 95.6 |
| Rust | 4 | serde for typed conversion, serde_json for interchange, indexmap for field order and regex for patterns | Crate archive / unpacked | 49.9 / 293.5 |
| CLI | 0 | Includes AnyVali Go and the Go runtime | Stripped Linux executable | 6,660.3 |

**What gets installed?** Archive sizes exclude separately resolved libraries. The Kotlin JVM classpath added serialization core and JetBrains annotations alongside serialization JSON and the Kotlin standard library. The Rust build resolved 19 external crates including the four direct ones and build-time derive machinery. Those crates do not ship as 19 separate runtime libraries. C++ can reuse an existing JSON target or compatible installation. Source counts exclude tests and package metadata. Actual disk use varies with the toolchain, shared caches and filesystem.

To repeat these measurements, use `npm pack --json`, `pip wheel --no-deps`, `dotnet pack -c Release`, `mvn package`, `gradle jar` and `cargo package` in the respective SDKs. Stage the root README for Python and Rust as in the release workflow. Sum archive member lengths for unpacked sizes. For source SDKs sum tracked file lengths under PHP `src`, C++ `include`, Ruby and Dart `lib`, and Go production `.go` files. Build the CLI with `go build -ldflags="-s -w"`. Inspect the graphs with `gradle dependencies --configuration runtimeClasspath` and `cargo tree -e normal`.

### Rust format check

A separate local release test called the email validator with the same valid address 10,000 times per batch over five batches. The median batch average fell from **70,367 ns to 47 ns per call** after caching fixed patterns. The stripped test executable changed from 2,136,952 to 2,134,688 bytes (Rust 1.101.0). This isolates repeated pattern compilation. It does not measure a full parse, cold start or user-supplied patterns. The address comparisons below retain their original CI results.

## JavaScript / TypeScript {#js}

Node 24. Compiled AnyVali beat Zod in mixed traffic in both runs. ArkType AOT led among parsers, and TypeBox led among boolean checks. The uncompiled AnyVali importer was slower than Zod. The larger varied workload below changes the ranking.

| Validator | Work | Mixed A | Mixed B | Valid A | Invalid A | Valid B | Invalid B |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| AnyVali | Parse | 514.5 | 564.8 | 317.7 | 423.9 | 322.7 | 516.4 |
| AnyVali AOT | Parse | 100.5 | 154.0 | 53.9 | 201.1 | 42.7 | 111.5 |
| AnyVali isValid | Boolean | 46.6 | 38.7 | 49.0 | 47.1 | 48.9 | 38.8 |
| Zod | Parse | 343.8 | 340.1 | 155.1 | 807.5 | 166.0 | 662.5 |
| ArkType | Parse | 76.5 | 223.8 | 39.3 | 132.9 | 31.6 | 182.5 |
| ArkType AOT | Parse | 43.7 | 22.1 | 36.7 | 72.7 | 25.3 | 19.8 |
| Valibot | Parse | 193.1 | 230.4 | 154.2 | 221.7 | 144.6 | 203.3 |
| Ajv | Boolean | 115.7 | 80.6 | 125.4 | 91.7 | 96.0 | 63.4 |
| TypeBox | Boolean | 33.3 | 16.7 | 34.3 | 28.8 | 19.0 | 15.1 |

## Python {#python}

Python 3.12. Pydantic was about 1.7× faster on mixed traffic. The largest gap was on invalid inputs. AnyVali was faster than python-jsonschema. Pydantic builds a strict model while jsonschema checks validity.

| Validator | Work | Mixed A | Mixed B | Valid A | Invalid A | Valid B | Invalid B |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| AnyVali | Parse | 1744.6 | 1851.2 | 839.9 | 2544.7 | 902.0 | 2698.0 |
| Pydantic | Model | 995.6 | 1075.5 | 897.6 | 1055.5 | 995.8 | 1124.3 |
| jsonschema | Boolean | 11202.3 | 11989.4 | 11492.7 | 11017.0 | 12170.1 | 11512.4 |

## Rust {#rust}

Stable Rust, release build. For a yes/no answer with `is_valid_with_context`, AnyVali took about 39 ns against 72–74 ns for jsonschema-rs. Full parsing cost about three times as much as the competing boolean check. Choose the parser when you need the owned value or ordered diagnostics.

| Validator | Work | Mixed A | Mixed B | Valid A | Invalid A | Valid B | Invalid B |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| AnyVali | Parse | 224.0 | 233.6 | 207.2 | 227.9 | 219.0 | 240.5 |
| AnyVali check | Boolean | 38.8 | 39.3 | 46.5 | 30.9 | 47.6 | 30.9 |
| jsonschema-rs | Boolean | 72.0 | 73.5 | 104.8 | 41.2 | 106.8 | 41.1 |

## PHP {#php}

PHP 8.3. AnyVali took less time than Opis in both mixed runs. The same PHP schema drives the browser forms below. Each library receives its preferred in-memory representation.

| Validator | Work | Mixed A | Mixed B | Valid A | Invalid A | Valid B | Invalid B |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| AnyVali | Parse | 4274.2 | 4107.6 | 4366.5 | 3979.6 | 4359.3 | 3849.9 |
| Opis | Validate | 6095.4 | 6002.4 | 6934.1 | 5347.0 | 6722.1 | 5177.0 |

## Go {#go}

Go 1.26.12. AnyVali took less than half the time of santhosh-tekuri/jsonschema in mixed traffic. Both received the same decoded maps.

| Validator | Work | Mixed A | Mixed B | Valid A | Invalid A | Valid B | Invalid B |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| AnyVali | Parse | 500.0 | 447.1 | 400.5 | 625.8 | 326.7 | 511.8 |
| jsonschema v5 | Validate | 1284.3 | 1112.2 | 1113.5 | 1769.2 | 924.6 | 1306.1 |

## Java {#java}

Java 21. AnyVali took less time for mixed inputs. The gap changed substantially between workers. The networknt adapter validates Jackson trees prepared outside the timer.

| Validator | Work | Mixed A | Mixed B | Valid A | Invalid A | Valid B | Invalid B |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| AnyVali | Parse | 434.6 | 609.2 | 454.5 | 538.6 | 406.2 | 762.1 |
| networknt | Validate | 843.1 | 807.4 | 406.9 | 1176.0 | 400.5 | 1346.5 |

## Kotlin {#kotlin}

JVM 21. The same networknt library led in both Kotlin runs. Java and Kotlin have separate AnyVali implementations and CI jobs. Treat each comparison independently.

| Validator | Work | Mixed A | Mixed B | Valid A | Invalid A | Valid B | Invalid B |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| AnyVali | Parse | 993.9 | 1021.8 | 706.9 | 1201.0 | 837.9 | 2433.0 |
| networknt | Validate | 694.6 | 704.1 | 370.6 | 1042.9 | 370.5 | 1066.6 |

## C# / .NET {#csharp}

.NET 10, Release build. AnyVali had lower mixed latency in both runs. JsonSchema.Net evaluated JSON nodes while AnyVali parsed dictionaries. Conversion happened before timing.

| Validator | Work | Mixed A | Mixed B | Valid A | Invalid A | Valid B | Invalid B |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| AnyVali | Parse | 1480.4 | 1170.6 | 1373.1 | 1654.8 | 995.7 | 1146.7 |
| JsonSchema.Net | Validate | 10696.9 | 12101.4 | 12474.4 | 10163.5 | 8474.7 | 13723.4 |

## C++ {#cpp}

GCC 12 with optimization enabled. The mixed ranking reversed between runs. AnyVali was quicker on valid inputs in run A, and Valijson was quicker on invalid ones. Treat mixed performance as close.

| Validator | Work | Mixed A | Mixed B | Valid A | Invalid A | Valid B | Invalid B |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| AnyVali | Parse | 474.9 | 495.2 | 456.4 | 471.7 | 468.8 | 492.5 |
| Valijson | Boolean | 477.4 | 482.2 | 611.6 | 327.9 | 629.0 | 329.8 |

## Ruby {#ruby}

Ruby 3.3. AnyVali took less time in both mixed runs, including the cost of constructing a parse result. JSONSchemer returns a decision.

| Validator | Work | Mixed A | Mixed B | Valid A | Invalid A | Valid B | Invalid B |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| AnyVali | Parse | 3800.3 | 4053.2 | 3508.7 | 3955.1 | 3713.3 | 4285.4 |
| JSONSchemer | Boolean | 10213.5 | 11088.4 | 11245.2 | 9246.2 | 12187.6 | 9917.6 |

## Dart / Flutter {#dart}

Stable Dart VM. AnyVali took around half the mixed time of json_schema. This is a VM measurement. Flutter rendering and Dart compiled to JavaScript are outside this test.

| Validator | Work | Mixed A | Mixed B | Valid A | Invalid A | Valid B | Invalid B |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| AnyVali | Parse | 389.1 | 341.0 | 200.8 | 563.4 | 173.2 | 505.1 |
| json_schema | Validate | 770.7 | 663.9 | 544.3 | 973.9 | 464.7 | 851.2 |

## JavaScript workloads {#workloads}

**Higher operations per second is better here.** These local tests use Node 26.12.1 on an Intel Xeon W-2295. Each cell is the median throughput from three processes, each using 15 timed batches after warmup. Mixed traffic is **80% valid** here. The CI address tables above use 50% valid and measure time per call instead.

The varied tests rotate 128 pairs of inputs and read a value or the issue count. A library that creates errors lazily can look much faster when the caller only checks success. The fixed form repeats one pair and reads just the decision.

### Varied addresses

Compiled AnyVali handled 7.65 million mixed addresses per second. ArkType AOT handled 5.34 million and led on valid addresses. Changing the share of invalid forms can change the ranking.

| Parse | Valid/s | Invalid/s | Mixed/s |
| --- | ---: | ---: | ---: |
| AnyVali native | 983,266 | 1,238,805 | 1,028,172 |
| AnyVali imported | 934,245 | 1,263,050 | 1,012,701 |
| AnyVali AOT | 9,849,587 | 5,734,279 | 7,652,373 |
| ArkType | 10,749,080 | 1,304,967 | 4,127,383 |
| ArkType AOT | 12,277,368 | 1,951,907 | 5,342,868 |
| Zod | 2,367,166 | 293,034 | 1,029,535 |
| Valibot | 2,251,857 | 1,575,105 | 2,030,550 |

| Boolean | Valid/s | Invalid/s | Mixed/s |
| --- | ---: | ---: | ---: |
| AnyVali isValid | 9,926,827 | 14,597,587 | 9,739,745 |
| Handwritten | 19,481,153 | 19,904,432 | 16,642,021 |
| Ajv | 6,077,395 | 9,374,647 | 6,429,421 |
| TypeBox | 13,068,749 | 15,501,903 | 12,010,152 |

### Varied checkouts

Each checkout has 10–30 items. ArkType led on valid checkouts by less than 1% over ArkType AOT. ArkType AOT led on invalid and mixed inputs. For mixed traffic it processed 1.25 million checkouts per second, compared with 740,236 for compiled AnyVali.

| Parse | Valid/s | Invalid/s | Mixed/s |
| --- | ---: | ---: | ---: |
| AnyVali native | 52,445 | 52,117 | 50,242 |
| AnyVali imported | 46,797 | 50,457 | 49,808 |
| AnyVali AOT | 981,212 | 452,921 | 740,236 |
| ArkType | 1,320,272 | 1,073,663 | 1,228,944 |
| ArkType AOT | 1,312,012 | 1,080,526 | 1,250,040 |
| Zod | 203,871 | 121,269 | 193,752 |

### Fixed address

| Parse | Valid/s | Invalid/s | Mixed/s |
| --- | ---: | ---: | ---: |
| AnyVali native | 1,240,204 | 1,094,939 | 1,348,246 |
| AnyVali imported | 1,334,971 | 979,774 | 1,260,130 |
| AnyVali AOT | 12,011,255 | 3,939,235 | 8,182,397 |
| ArkType | 27,687,508 | 3,172,803 | 9,743,394 |
| ArkType AOT | 31,701,767 | 28,756,769 | 27,992,741 |
| Zod | 3,331,552 | 848,230 | 1,228,775 |
| Valibot | 2,581,311 | 1,109,522 | 1,897,901 |

| Boolean | Valid/s | Invalid/s | Mixed/s |
| --- | ---: | ---: | ---: |
| Ajv | 8,709,902 | 19,760,245 | 9,818,732 |
| TypeBox | 41,719,915 | 49,492,714 | 32,331,161 |
| Handwritten | 43,248,594 | 47,374,234 | 33,301,937 |
| AnyVali isValid | 12,536,705 | 25,683,975 | 12,954,535 |

### Other application workloads

These rows compare native AnyVali schemas with their exported and reimported equivalents. The API workload validates 250 records at once. One CSV operation covers 10,000 rows. The recursive tree failure exceeds the depth limit.

| Workload | Schema | Valid/s | Invalid/s | Mixed/s |
| --- | ---: | ---: | ---: | ---: |
| login | native | 1,546,723 | 1,256,442 | 1,465,739 |
| login | imported | 1,597,437 | 1,543,028 | 1,575,255 |
| registration | native | 743,882 | 583,027 | 676,750 |
| registration | imported | 767,944 | 591,536 | 712,133 |
| checkout | native | 49,384 | 48,009 | 50,613 |
| checkout | imported | 49,595 | 51,006 | 49,711 |
| api | native | 4,212 | 4,272 | 4,503 |
| api | imported | 4,368 | 4,280 | 4,209 |
| payment | native | 1,245,617 | 1,045,475 | 1,179,392 |
| payment | imported | 1,301,461 | 1,076,616 | 1,175,255 |
| webhook | native | 329,520 | 283,123 | 344,442 |
| webhook | imported | 351,278 | 304,553 | 341,336 |
| csv-10000 | native | 134 | 133 | 142 |
| csv-10000 | imported | 132 | 122 | 126 |
| config | native | 1,411,423 | 1,164,867 | 1,320,182 |
| config | imported | 1,445,580 | 1,169,380 | 1,358,556 |
| tree | native | 41,280 | 3,366 | 12,959 |
| tree | imported | 45,817 | 3,410 | 13,080 |

## Browser forms {#browser}

Five fresh Chromium contexts per application, using local production builds and the same PHP service. Ready time ends when the submit button is enabled. Submit time runs from click to a confirmed response. Script bytes are decoded JavaScript, before compression. The two Vue builds isolate the change in validation strategy. Next.js includes a different framework and request path.

| Form | Ready (ms) | Submit (ms) | Script bytes |
| --- | ---: | ---: | ---: |
| Vue runtime | 73.2 | 55.7 | 99,761 |
| Vue compiled | 69.0 | 57.8 | 69,418 |
| Next.js | 136.0 | 54.2 | 487,089 |

The compiled Vue form shipped 30,343 fewer decoded JavaScript bytes. These medians include browser and local server work. They cannot predict a visitor’s network latency. All three forms still send the data to PHP for validation.

## Bundles and startup {#bundles}

Vite 8.4.6 built each validator as an isolated ES module. Raw, gzip and Brotli sizes are bytes. Build times are single observations in milliseconds. They include the ArkType plugin when enabled. AnyVali code generation runs before the build timer, so the build column excludes that work.

### Address modules

| Module | Raw | Gzip | Brotli | Build (ms) |
| --- | ---: | ---: | ---: | ---: |
| AnyVali native | 17,520 | 5,316 | 4,807 | 70.8 |
| AnyVali imported | 33,538 | 8,385 | 7,554 | 25.7 |
| AnyVali AOT | 1,791 | 772 | 681 | 13.0 |
| ArkType | 388,101 | 125,358 | 108,065 | 106.7 |
| ArkType AOT | 4,111 | 1,654 | 1,488 | 492.8 |
| Zod | 80,906 | 22,217 | 19,790 | 48.2 |
| Valibot | 3,766 | 1,384 | 1,252 | 21.0 |
| Ajv | 160,253 | 45,206 | 39,893 | 67.3 |
| TypeBox | 82,996 | 19,675 | 17,207 | 43.0 |
| Handwritten | 179 | 153 | 124 | 13.2 |
| AnyVali isValid | 783 | 360 | 319 | 12.4 |

### Checkout modules

| Module | Raw | Gzip | Brotli | Build (ms) |
| --- | ---: | ---: | ---: | ---: |
| AnyVali native | 22,277 | 6,250 | 5,659 | 18.2 |
| AnyVali imported | 33,815 | 8,456 | 7,608 | 20.1 |
| AnyVali AOT | 4,675 | 1,397 | 1,234 | 13.1 |
| ArkType | 388,264 | 125,433 | 108,115 | 110.3 |
| ArkType AOT | 6,872 | 2,431 | 2,215 | 364.0 |
| Zod | 86,463 | 23,491 | 20,867 | 40.5 |

### Repeated schemas

Each additional form changes one limit. Repetition helps compression. At 500 schemas, generated code is larger than one 772-byte gzip module, even with shared factories.

| Strategy | Forms | Raw | Gzip | Brotli | Build (ms) |
| --- | ---: | ---: | ---: | ---: | ---: |
| AnyVali imported | 10 | 36,274 | 8,461 | 7,580 | 21.3 |
| AnyVali AOT | 10 | 2,403 | 925 | 816 | 12.2 |
| AnyVali imported | 50 | 48,444 | 8,778 | 7,718 | 21.2 |
| AnyVali AOT | 50 | 3,213 | 1,051 | 872 | 13.1 |
| AnyVali imported | 100 | 63,694 | 9,217 | 7,830 | 25.7 |
| AnyVali AOT | 100 | 4,263 | 1,177 | 935 | 13.1 |
| AnyVali imported | 500 | 185,694 | 11,042 | 8,446 | 38.5 |
| AnyVali AOT | 500 | 12,663 | 2,219 | 1,264 | 14.9 |

### First use

Median of three single observations for the fixed address in Node. Modules share a process and import order can affect these timings. Steady-state validation excludes this cost.

| Module | Import (ms) | First call (ms) |
| --- | ---: | ---: |
| AnyVali native | 1.154 | 0.503 |
| AnyVali imported | 2.506 | 0.500 |
| AnyVali AOT | 0.697 | 0.219 |
| ArkType | 26.504 | 16.004 |
| ArkType AOT | 0.853 | 0.161 |
| Zod | 7.728 | 1.522 |
| Valibot | 0.899 | 0.292 |
| Ajv | 40.907 | 0.218 |
| TypeBox | 5.767 | 0.050 |
| Handwritten | 0.627 | 0.065 |
| AnyVali isValid | 0.596 | 0.180 |

## Reproduce the measurements {#reproduce}

The [benchmark guide](https://github.com/BetterCorp/AnyVali/blob/1b17746cf1a0ca643e00659c064c9705b488f732/benchmarks/README.md) lists prerequisites and commands. Build each SDK first, then run `bash benchmarks/portable/run.sh rust python` from the repository root or substitute your target SDKs. Compare the [PHP export](https://github.com/BetterCorp/AnyVali/blob/1b17746cf1a0ca643e00659c064c9705b488f732/benchmarks/portable/address.json) with the [input cases](https://github.com/BetterCorp/AnyVali/blob/1b17746cf1a0ca643e00659c064c9705b488f732/benchmarks/portable/cases.json).

Run `npm run bench` and `npm run browser` from the benchmark workspace after setup. Local measurements used Node 26.12.1, Chromium 161, Vue 3.5.48 and Next.js 16.5.3. The Node throughput and bundle sample comes from [6eeaf1f](https://github.com/BetterCorp/AnyVali/tree/6eeaf1f8a21270f2d610840f152c671900ca6d20/benchmarks). The JavaScript validators did not change between these two revisions.

Comparison versions include Zod 4.6.7, ArkType 3.0.11, Valibot 1.6.0, Ajv 8.21.0, TypeBox 0.34.52, Pydantic 2.12.5, python-jsonschema 4.25.1, Opis 2.6.3, Go jsonschema 5.3.1, networknt 1.5.6 with Jackson 2.18.13, JsonSchema.Net 7.3.4, jsonschema-rs 0.33.0, JSONSchemer 2.5.0, Valijson 1.0 and Dart json_schema 5.2.3.
