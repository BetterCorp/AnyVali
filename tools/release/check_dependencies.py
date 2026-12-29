"""Review changes to SDK consumer dependencies separately from dev tools."""
import json
from pathlib import Path
import tomllib
import xml.etree.ElementTree as ET

SDK = Path(__file__).resolve().parents[2] / "sdk"


def check(name, actual, expected=()):
    added = set(actual) - set(expected)
    missing = set(expected) - set(actual)
    if added or missing:
        raise SystemExit(f"{name} production dependencies changed. "
                         f"Added {sorted(added)}, missing {sorted(missing)}. "
                         "Review consumer impact and update the benchmark inventory.")


def check_manifests(sdk):
    npm = json.loads((sdk / "js/package.json").read_text())
    for key in ("dependencies", "optionalDependencies", "peerDependencies",
                "bundledDependencies", "bundleDependencies"):
        check(f"npm {key}", npm.get(key, []))

    composer = json.loads((sdk / "php/composer.json").read_text())
    check("Composer", composer["require"], {"php", "ext-filter", "ext-ctype", "ext-mbstring"})

    python = tomllib.loads((sdk / "python/pyproject.toml").read_text())["project"]
    check("Python", python.get("dependencies", []))
    if "dependencies" in python.get("dynamic", []):
        raise SystemExit("Review dynamic Python dependencies")

    rust = tomllib.loads((sdk / "rust/Cargo.toml").read_text())
    check("Rust", rust["dependencies"], {"serde", "serde_json", "indexmap", "regex"})
    for target, config in rust.get("target", {}).items():
        check(f"Rust {target}", config.get("dependencies", {}))

    java = ET.parse(sdk / "java/pom.xml")
    for parent in [java.getroot(), *java.findall("./{*}profiles/{*}profile")]:
        check("Maven", (dep.findtext("{*}artifactId")
                        for dep in parent.findall("./{*}dependencies/{*}dependency")
                        if dep.findtext("{*}scope") != "test"))

    project = ET.parse(sdk / "csharp/src/AnyVali/AnyVali.csproj")
    for kind in ("PackageReference", "ProjectReference"):
        check(f"NuGet {kind}", (ref.get("Include", "") for ref in project.iterfind(f".//{kind}")))


if __name__ == "__main__":
    check_manifests(SDK)
