from __future__ import annotations

import re
import shutil
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
OUTPUT_DIR = ROOT / ".docs-build"

SOURCE_FILES = [
    Path("README.md"),
    Path("CONTRIBUTING.md"),
    Path("LICENSE"),
    Path("docs/overview.md"),
    Path("docs/benchmarks.md"),
    Path("docs/cli.md"),
    Path("docs/api.md"),
    Path("docs/development.md"),
    Path("docs/release-process.md"),
    Path("docs/numeric-semantics.md"),
    Path("docs/portability-guide.md"),
    Path("docs/sensitive-data.md"),
    Path("docs/sdk-authors-guide.md"),
    Path("docs/sdk-js.md"),
    Path("docs/sdk-python.md"),
    Path("docs/sdk-go.md"),
    Path("docs/sdk-rust.md"),
    Path("docs/sdk-csharp.md"),
    Path("docs/sdk-java.md"),
    Path("docs/sdk-kotlin.md"),
    Path("docs/sdk-php.md"),
    Path("docs/sdk-ruby.md"),
    Path("docs/sdk-cpp.md"),
    Path("docs/sdk-dart.md"),
    Path("docs/dart-setup-publishing.md"),
    Path("spec/spec.md"),
    Path("spec/json-format.md"),
    Path("spec/corpus/README.md"),
]

STATIC_FILES = [
    Path("docs/robots.txt"),
    Path("docs/llms.txt"),
]


def destination_for(source: Path) -> Path:
    if source == Path("README.md"):
        return OUTPUT_DIR / "index.md"
    return OUTPUT_DIR / source


def copy_assets(destination: Path) -> None:
    assets_dir = destination / "assets"
    assets_dir.mkdir(parents=True, exist_ok=True)

    logo_source = ROOT / "logo.png"
    if logo_source.exists():
        shutil.copy2(logo_source, assets_dir / "logo.png")
        shutil.copy2(logo_source, assets_dir / "favicon.png")


def main() -> None:
    shutil.rmtree(OUTPUT_DIR, ignore_errors=True)
    OUTPUT_DIR.mkdir(parents=True, exist_ok=True)

    for relative_source in SOURCE_FILES:
        source_path = ROOT / relative_source
        content = source_path.read_text(encoding="utf-8")

        if relative_source == Path("README.md"):
            # Package registries need absolute links. Inside MkDocs use local routes.
            content = re.sub(
                r"\]\(https://github\.com/BetterCorp/AnyVali/blob/(?:master|[0-9a-f]{40})/(?=docs/|LICENSE|CONTRIBUTING\.md)",
                "](",
                content,
            )
            content = content.replace('src="https://raw.githubusercontent.com/BetterCorp/AnyVali/master/logo.png"',
                                      'src="assets/logo.png"')
            content = content.replace('href="https://github.com/BetterCorp/AnyVali/blob/master/CONTRIBUTING.md"',
                                      'href="CONTRIBUTING/"')
        destination_path = destination_for(relative_source)
        destination_path.parent.mkdir(parents=True, exist_ok=True)
        destination_path.write_text(content, encoding="utf-8")

    copy_assets(OUTPUT_DIR)

    for static_file in STATIC_FILES:
        source_path = ROOT / static_file
        if source_path.exists():
            destination_path = OUTPUT_DIR / source_path.name
            shutil.copy2(source_path, destination_path)


if __name__ == "__main__":
    main()
