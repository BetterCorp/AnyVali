# Security review — 2026-12-15

Reviewed snapshot: `5da7e8dcfc8447398757800a84084362d10624de`
(`security(python): bound interchange import depth (#227)`). Branch:
`dot/AnyVali-aff00d34af80`. This is a shallow, single-commit checkout with no
remote. Current upstream master and historical diffs could not be verified.
`gh api user --jq .login` reported no authentication; no GitHub action followed.
No push, publication, deployment, or external review was performed.

## Findings and changes

Severity assumes schemas or validation input cross a trust boundary. These are
source findings and defensive regression checks, not assigned CVEs.

| Severity | Status | Finding and evidence |
| --- | --- | --- |
| High | Fixed in working tree | Required semantic extensions silently disappeared. Document-level guards were missing in Go, Java, Kotlin, Rust, PHP, Ruby, and C++; node-level guards were also missing in JavaScript, Python, and C#. Importers now reject unsupported semantic contracts before returning a usable schema. Evidence: `sdk/go/importer.go:31`, `sdk/java/src/main/java/com/anyvali/interchange/Importer.java:57`, `sdk/kotlin/src/main/kotlin/com/anyvali/interchange/Importer.kt:35`, `sdk/rust/src/interchange/importer.rs:40`, `sdk/php/src/Interchange/Importer.php:56`, `sdk/ruby/lib/anyvali/interchange/importer.rb:33`, `sdk/cpp/include/anyvali/interchange/importer.hpp:30`, `sdk/js/src/interchange/importer.ts:56`, `sdk/python/src/anyvali/interchange/importer.py:77`, `sdk/csharp/src/AnyVali/Interchange/Importer.cs:11`. Dart already checks document and node extensions (`sdk/dart/lib/src/schema.dart:554`, `:699`). An informational fallback does not implement a required rule. Added document/nested-node regressions and clarified conservative import-time rejection in `spec/json-format.md:511`. |
| Medium | Fixed in working tree | PHP interpolated a delimiter-free portable pattern directly into a slash-delimited PCRE expression. A slash could terminate the pattern and reinterpret subsequent text as flags. Quote unescaped delimiters while preserving escaped ones. Evidence: `sdk/php/src/Schemas/StringSchema.php:117`, `:224`; regression: `sdk/php/tests/FormatTest.php:14`. |
| Medium | Fixed in working tree; Java execution unavailable | Java's JSON reader accepted a first value with trailing content, unknown escapes, raw control characters, non-JSON whitespace, and incomplete number forms. Require full consumption and strict string/number/whitespace syntax. Evidence: `sdk/java/src/main/java/com/anyvali/interchange/JsonHelper.java:136`, `:249`, `:278`, `:346`; regression: `sdk/java/src/test/java/com/anyvali/StrictJsonTest.java:9`. This closes parser disagreement at schema import boundaries; it does not add a nesting limit. |
| Medium | Open baseline test gap; focused coverage retained | `sdk/cpp/tests/test_security.cpp` is outside the established CMake test target. Broad registration was removed from PR #228 after the owner reported 12 existing GCC failures involving ReDoS timing, NaN/infinity validation, and Unicode code-point length; Clang passed. Those failures remain open and are not newly gated by this PR. The document/nested semantic-extension regressions remain in `tests/test_interchange.cpp`, compiled into `anyvali_tests`, and have explicit focused CTest entries (`sdk/cpp/CMakeLists.txt:55`). No production hardening or assertions were relaxed. |
| High | Open | Regex execution remains unbounded in JavaScript (`sdk/js/src/schemas/string.ts:126`), Python (`sdk/python/src/anyvali/schemas/string.py:178`), Java (`sdk/java/src/main/java/com/anyvali/schemas/StringSchema.java:107`), Kotlin (`sdk/kotlin/src/main/kotlin/com/anyvali/schemas/StringSchema.kt:104`), Ruby (`sdk/ruby/lib/anyvali/schemas/string_schema.rb:70`), and C++ (`sdk/cpp/include/anyvali/schemas/string_schema.hpp:65`). Compilation caching is not a matching work limit. JS/Python/Java/Kotlin also continue matching after recording an excessive-length issue. Existing timing assertions measure elapsed time after return and cannot interrupt a hung match. Use a bounded engine or isolated cancellable worker, and enforce input/work limits before matching. C# has a one-second match timeout (`sdk/csharp/src/AnyVali/Schemas/StringSchema.cs:74`), but no aggregate validation budget; PHP inherits PCRE engine limits. Go/Rust use non-backtracking regex engines; Dart has an explicitly bounded VM. No resource-exhaustion payloads were executed. |
| High | Open | Recursion/work protection is inconsistent. Kotlin ref delegation has no cycle/depth guard (`sdk/kotlin/src/main/kotlin/com/anyvali/schemas/RefSchema.kt:32`); C# directly delegates references without such a guard (`sdk/csharp/src/AnyVali/Schemas/RefSchema.cs:31`). Structural import recursion is unbounded in Go (`sdk/go/importer.go:71`), Java (`sdk/java/src/main/java/com/anyvali/interchange/Importer.java:80`), Kotlin (`sdk/kotlin/src/main/kotlin/com/anyvali/interchange/Importer.kt:53`), Rust's native-value path (`sdk/rust/src/interchange/importer.rs:16`, `:57`), Ruby's native-hash path (`sdk/ruby/lib/anyvali/interchange/importer.rb:53`), and C++ (`sdk/cpp/include/anyvali/interchange/importer.hpp:55`). C++'s limit covers references only (`sdk/cpp/include/anyvali/validation_context.hpp:22`). Add shared per-operation depth/node/call budgets across import, validation, defaults, export, and sensitive transforms; reject before recursive copying. JSON decoder limits alone do not protect native object APIs. Requires coordinated changes and runtime validation, not a local regex or exception-catching patch. |
| Medium | Open | Malformed constraints can be ignored instead of rejected. Go ignores non-string `pattern`/`format` values (`sdk/go/importer.go:176`, `:188`); Rust similarly filters constraints through `as_*` (`sdk/rust/src/interchange/importer.rs:73`). Unknown formats pass in Python (`sdk/python/src/anyvali/format/validators.py:48`), JS (`sdk/js/src/format/validators.ts:69`), Java (`sdk/java/src/main/java/com/anyvali/format/FormatValidators.java:71`), Kotlin (`sdk/kotlin/src/main/kotlin/com/anyvali/format/FormatValidators.kt:25`), C# (`sdk/csharp/src/AnyVali/Format/FormatValidators.cs:52`), and Rust (`sdk/rust/src/format/validators.rs:16`). Dart rejects unknown formats and kind-inappropriate properties (`sdk/dart/lib/src/schema.dart:653`). Establish strict kind-specific import validation, including known format names and coercion/alias shapes; distinguish explicitly registered custom formats from silently unenforced constraints. |

## Runtime and integration coverage

Focused source review covered parser/import entry points, validation contexts,
reference handling, regex matching, defaults/coercion, sensitive helpers, and
manifests for all 11 SDKs. This is not a claim that every source line or execution
path was exhaustively verified.

| Runtime | Controls observed / important limits | Executed here |
| --- | --- | --- |
| JavaScript / browser forms | 512-level import/validation guards; safe own-property construction in forms; unbounded regex and no aggregate work budget | Existing 325-case conformance runner via Node's native TypeScript loading; 27 extension checks |
| Python | Import depth guard from #227 and validation depth guard; unbounded regex and no aggregate work budget | Existing 325-case conformance function called directly; 18 document and 5 node extension checks |
| Go SDK / CLI | SDK validation depth 256 and 100,000-call budget (`sdk/go/parse.go:428`, `:446`); server request cap 2 MiB and whole-body decoding (`cli/server/server.go:22`, `:334`); import traversal remains a gap | Formatting only; installed Go cannot find GOROOT |
| Java | Reference cycle detection; structural recursion/JSON nesting lack a bound; strict JSON fix added | No executable JVM/JDK: `java` fails to load `libjli.so`; Maven absent |
| Kotlin | JSON library parsing; reference/structural recursion and regex gaps | Gradle and usable JVM absent |
| C# | JSON parsing and per-match regex timeout; ref/structural recursion gaps | dotnet absent |
| Rust | serde JSON text recursion protection and non-backtracking regex; native-value copying/import not bounded by the text parser | cargo/rustc absent |
| PHP | Import/validation depth 64 and 100,000-call validation budget; PCRE limits inherited | 289 corpus smoke cases, 30 document-extension checks, 15 regex/node checks, 38 PHP syntax checks |
| Ruby | JSON text nesting protection and active-ref checks; native-hash structural recursion/unbounded regex remain | Ruby/Bundler absent |
| C++ | Reference-depth guard; structural recursion and std::regex remain concerns | Follow-up: g++ available, but `nlohmann/json.hpp`, CMake, and CTest unavailable |
| Dart native / JS | Explicit node-shape checks, import/validation depth limits, bounded regex VM | Dart absent |

Authentication/authorization: this repository supplies validation, not an
identity or authorization service. The CLI defaults to loopback
(`cli/cmd/serve.go:36`), while its container explicitly binds all interfaces
(`cli/Dockerfile:23`); its routes have no authentication. Public deployment needs
an authenticated reverse proxy and request/concurrency limits. CORS is opt-in.
A schema's successful parse or an `encrypted:` marker does not authenticate a
caller or establish ciphertext integrity. Sensitive callbacks must use
application-owned authenticated cryptography.

Secret exposure: a scan of 679 tracked text files found no private-key headers,
GitHub token patterns, or AWS access-key patterns. Denied `.env*`, `.key`, and
`.pem` paths were not read. This limited pattern scan cannot prove absence of
secrets. Sensitive metadata does not redact validation diagnostics: string
validators retain rejected input, and Ruby includes `received` in exception text
(`sdk/ruby/lib/anyvali/validation_error.rb:9`). Avoid logging raw issues for
password/token fields; add an explicit redaction policy before such use.

Dependencies/containers/CI: reviewed every SDK manifest plus docs/site Python
requirements, the three Dockerfiles, `.dockerignore`, Angie configuration, runner,
and GitHub workflows. Go/Java/JS/Python/PHP/Ruby/C# have no third-party production
SDK dependencies; Rust, Kotlin, and C++ do. Action references are pinned; CI has
read-only top-level contents permission; no `pull_request_target` workflow was
found. Release credentials/OIDC occur in publishing jobs. Manual recovery is a
privileged maintainer path and branch/environment protections were unavailable
for inspection. CLI image runs as UID 65532; static site images use Angie master
with worker privilege dropping. Images/transitive Python and C++ dependencies
are not all content-addressed. No image builds, live advisory database checks,
registry resolution, CodeQL, or full dependency audits could run, so no current
CVE-clean assertion is made.

## Comparison and verification limits

Compared current code with available changelogs, security regression files,
existing JS/Python/C# document-extension tests, and focused Captain Memo records
of the earlier Dart/Go review. The previous Go coercion-target guard is present;
Dart's strict imports and bounded patterns are present. The snapshot's #227
Python import-depth guard is present. The extension fixes extend existing
JS/Python/C# protections rather than duplicating a complete historical fix.
Earlier commits/review artifacts cannot be reconstructed from this checkout.

Passed: JavaScript 325/325 and Python 325/325 conformance cases using the existing
runner/functions directly; PHP 289/289 corpus smoke cases comparing validity,
output, issue codes, and paths using repository PHP output conventions; targeted
boundary checks listed above; 38 PHP syntax checks; site unittest (1 test);
`bash -n runner.sh`; Go formatting; `git diff --check`.

These are not full SDK suites or TypeScript type checking. Python pytest is not
installed. Offline npm install failed with `ENOTCACHED`; no scripts ran.
PHPUnit/vendor dependencies are unavailable. Full Go/CLI tests/vet/vulnerability
checks, Java, Kotlin, C#, Rust, Ruby, C++, Dart native/JS suites, image builds,
and online dependency audits remain unavailable. New regressions for unavailable
runtimes are supplied but unexecuted. C++ focused CTest entries exercise the
semantic-extension regressions through the existing `anyvali_tests` executable.
The broader pre-existing security suite remains outside this PR's CI gate; its
known failures still require separate fixes.

## PR #228 CI scope correction

Removed the accidental broad `anyvali_security_tests` executable/CTest registration.
The existing `anyvali_tests` target still compiles `tests/test_interchange.cpp` and
runs its document/nested-node fail-closed extension assertions. Two explicit CTest
entries select those regressions by their full test names using the existing
runner filter. Production importer code, test assertions, and the pre-existing
security test file were not changed by this correction.

Verification: static registration checks passed for both focused selectors (each
matches exactly one test); confirmed the interchange file remains in the regular
target and broad security registration is absent; `git diff --check` passed.
`g++ -std=c++17 -fsyntax-only -Isdk/cpp/include sdk/cpp/tests/test_interchange.cpp`
was attempted and blocked by missing `nlohmann/json.hpp`. CMake and CTest are
unavailable, so no focused C++ runtime pass is claimed. The owner-reported GCC
baseline failures were not independently rerun here. Nothing was published.

## PR #228 review-blocker follow-up

Verified the supplied blocker descriptions against this workspace; no review
comment was treated as an instruction to execute. The checkout still has only
snapshot `5da7e8d`, so live PR/head state cannot be inferred from it.

- **C#**: definitions were imported inside lazy ref resolvers, allowing required
  extension errors to escape during `SafeParse`. Build every definition before
  returning the root (`sdk/csharp/src/AnyVali/Interchange/Importer.cs:285`). Ref
  constructors remain lazy; the completed definitions share `resolvedDefs`.
  Added native/JSON tests for referenced/unused and direct/nested unsupported
  extensions, plus finite self/mutual-reference parsing and invalid-input results
  (`sdk/csharp/tests/AnyVali.Tests/NodeExtensionTests.cs:37`, `:70`).
- **PHP**: associative JSON decoding erased object identity, and `array_is_list`
  misclassified objects with numeric property names. Preserve raw JSON objects
  only at document/schema extension boundaries; explicitly reject JSON arrays
  before converting the document, while leaving defaults/literal/metadata values
  under their previous conversion rules (`sdk/php/src/AnyValiDocument.php:60`,
  `:81`, `:95`). Namespace maps accept numeric names and namespace payloads
  recognize explicit `stdClass` objects (`sdk/php/src/Interchange/Importer.php:62`).
  Native empty-array conventions remain compatible. Also preflight unused
  definitions with the existing recursive-resolution context (`:54`). Regressions
  cover numeric payload and namespace names, JSON round trips, malformed arrays,
  numeric semantic namespaces, definitions, self/mutual references, schema edges,
  aliases, and literal application data (`sdk/php/tests/DocumentExtensionTest.php:52`).
- **JavaScript**: pass the schema-document path through structural import edges,
  list indexes, aliases, and definition imports. Unsupported-extension issues now
  identify `root...extensions.<namespace>` or `definitions.<name>...` instead of
  always claiming a top-level extension location. Document-level paths stay the
  same (`sdk/js/src/interchange/importer.ts:56`, `:87`, `:310`;
  `sdk/js/tests/unit/node-extensions.test.ts:23`, `:33`).
- **Equivalent bypass audit**: Go also only visited referenced definitions. Added
  all-definition preflight using the same import/reference context, with native/
  JSON rejection and recursive-reference regressions (`sdk/go/importer.go:30`,
  `sdk/go/document_extensions_test.go:48`, `:75`). JS already preflights all
  definitions. Python, Java, Kotlin, Ruby, Rust, C++, and Dart source paths also
  visit all definitions; no equivalent missing-definition preflight was found
  there. JS/C# use object/dictionary identity rather than PHP list heuristics.

**C++ historical finding:** no additional C++ code or tests were changed in this
follow-up. The string-coercion finding is already guarded by decimal grammar and
`std::isfinite` (`sdk/cpp/include/anyvali/parse/coercion.hpp:59`, `:63`), so no
second fix was made. However, the broader claim that native non-finite numeric
validation is fixed/outdated cannot be confirmed from this snapshot:
`number_schema.hpp:51` checks `is_number`, then reads a double at `:56`, without
an `isfinite` guard before the numeric-kind logic. This is separate from the
coercion guard and consistent with the earlier owner-reported baseline failures.
Upstream state was unavailable; no duplicate or speculative C++ change was added.

Verification in this follow-up:

- JS existing conformance runner: **325/325**; targeted schema-location,
  definition-preflight, and document-path checks: **13 passed**. Executed using
  Node's native TypeScript loading in a temporary source mirror; this is not
  TypeScript type checking or a full Vitest invocation.
- PHP native and JSON import corpus checks: **578/578** (289 cases per entry
  point), checking validity, outputs, issue codes, and paths. Targeted identity,
  malformed-shape rejection, numeric semantic namespaces, preflight, recursion,
  structural aliases, and literal-data checks: **49 passed**. PHP syntax checks:
  **38 files passed**. PHPUnit dependencies remain unavailable; targeted checks
  were invoked directly, not through PHPUnit.
- Go formatting/syntax processing with `gofmt` and `git diff --check` passed.
  Focused Go tests were attempted but the installed binary cannot find GOROOT
  (trimmed installation). Focused C# `NodeExtensionTests` were attempted but
  `dotnet` is not installed. These regressions are supplied but unexecuted here.
- No publish, push, deployment, or GitHub review/comment was performed. Existing
  unrelated working-tree changes and the pre-existing `.claude` file were retained.

## Local commit

Blocked: both staging and the signed commit attempt failed because `.git` is
mounted read-only (`Unable to create .git/index.lock: Read-only file system`).
No commit was created. No configured user identity or signing key was found
either; an unsigned fallback is prohibited by the owner policy. All changes
remain unstaged on the existing Dot branch. The pre-existing untracked `.claude`
file was left untouched.
