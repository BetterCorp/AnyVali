"""Check the common contract and preserve raw same-process measurements."""
import json
import os
import platform
import statistics
import sys
from pathlib import Path

LIBRARIES = {
    "js": ["AnyVali-AOT", "AnyVali-isValid", "Zod", "ArkType", "ArkType-AOT", "Valibot", "Ajv", "TypeBox"],
    "python": ["Pydantic", "jsonschema"],
    "php": ["Opis"],
    "go": ["jsonschema-go"],
    "java": ["networknt"],
    "kotlin": ["networknt"],
    "ruby": ["JSONSchemer"],
    "cpp": ["Valijson"],
    "rust": ["AnyVali-isValid", "jsonschema-rs"],
    "dart": ["json_schema"],
    "csharp": ["JsonSchema.Net"],
}
MODES = ("valid", "invalid", "mixed")
CALLS = 5000


def check_cases(directory=Path(__file__).parent):
    root = json.loads((directory / "address.json").read_text())["root"]
    schema = json.loads((directory / "address.schema.json").read_text())
    props = {key: {"type": rule["kind"], "minLength": rule["minLength"],
                   "maxLength": rule["maxLength"]}
             for key, rule in root["properties"].items()}
    if schema != {"type": "object", "properties": props, "required": root["required"]}:
        raise ValueError("JSON Schema and AnyVali fixture differ")
    cases = json.loads((directory / "cases.json").read_text())
    if not cases or len(cases) % 2 or CALLS % len(cases):
        raise ValueError("Expected complete valid/invalid pairs per batch")
    for i, case in enumerate(cases):
        valid = all(isinstance(case.get(k), str) and
                    p["minLength"] <= len(case[k]) <= p["maxLength"]
                    for k, p in props.items())
        if valid != (i % 2 == 0):
            raise ValueError(f"Bad fixture at index {i}")


def summarize(language, lines):
    samples = {name: {mode: [] for mode in MODES}
               for name in ["AnyVali", *LIBRARIES[language]]}
    for line in lines:
        if not line.startswith("ns "):
            print(line.rstrip(), file=sys.stderr)
            continue
        _, name, mode, elapsed = line.split()
        if name not in samples or mode not in MODES:
            raise ValueError(f"Unknown benchmark series: {name}/{mode}")
        if int(elapsed) <= 0:
            raise ValueError("Invalid elapsed time")
        samples[name][mode].append(int(elapsed) / CALLS)
    table = [f"### {language} address decisions (median ns/call)",
             "| Library | Valid | Invalid | 50% valid | Mixed vs AnyVali |",
             "|---|---:|---:|---:|---:|"]
    for name, batches in samples.items():
        if any(len(values) != 6 for values in batches.values()):
            raise ValueError(f"Incomplete results for {language}/{name}")
        valid, invalid, mixed = [statistics.median(v[1:]) for v in batches.values()]
        if name == "AnyVali":
            baseline = mixed
        table.append(f"| {name} | {valid:.1f} | {invalid:.1f} | {mixed:.1f} | {baseline/mixed:.2f}× |")
    table.append("\nRatio above 1 means more decisions per second than AnyVali. Output and error work varies.")
    report = "\n".join(table) + "\n"
    print(report)
    if os.getenv("GITHUB_STEP_SUMMARY"):
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as out:
            out.write(report)
    result = dict(language=language, revision=os.getenv("GITHUB_SHA"), host=platform.platform(),
                  calls_per_batch=CALLS, warmup_batches=1, ns_per_call=samples)
    Path(f"../results/portable-{language}.json").write_text(json.dumps(result, indent=2))


if __name__ == "__main__":
    check_cases()
    summarize(sys.argv[1], sys.stdin)
