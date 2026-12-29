"""Check both published trees after running the site and strict docs builds."""
import csv
import re
import unittest
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urljoin, urlsplit

from benchmarks.portable.report import LIBRARIES

ROOT = Path(__file__).resolve().parents[2]
DOCS = ROOT / "dist-docs"
SITE = ROOT / "dist-site"


class Page(HTMLParser):
    def __init__(self, path):
        super().__init__()
        self.links = []
        self.ids = set()
        self.tables = {}
        self.heading = None
        self.cell = None
        self.feed(path.read_text(encoding="utf-8"))

    def handle_starttag(self, tag, attrs):
        attributes = dict(attrs)
        if "id" in attributes:
            self.ids.add(attributes["id"])
        if tag == "img" and "src" in attributes:
            self.links.append(attributes["src"])
        if tag == "a" and "href" in attributes:
            self.links.append(attributes["href"])
        if tag in ("h2", "h3"):
            self.heading = attributes.get("id")
        if tag == "table":
            self.tables.setdefault(self.heading, []).append([])
        if tag == "tr":
            self.tables[self.heading][-1].append([])
        if tag in ("th", "td"):
            self.cell = ""

    def handle_data(self, data):
        if self.cell is not None:
            self.cell += data

    def handle_endtag(self, tag):
        if tag in ("th", "td"):
            self.tables[self.heading][-1][-1].append(self.cell.strip())
            self.cell = None


class PublicationTests(unittest.TestCase):
    def test_both_sites_publish_the_same_results_and_all_comparators(self):
        site = Page(SITE / "benchmarks/index.html")
        docs = Page(DOCS / "docs/benchmarks/index.html")
        self.assertEqual(site.tables, docs.tables)
        boolean = {"AnyVali-isValid", "jsonschema-rs", "jsonschema", "Valijson",
                   "JSONSchemer", "Ajv", "TypeBox"}
        with (ROOT / "benchmarks/portable/1b17746.csv").open() as source:
            timings = {(r["run"], r["sdk"], r["library"]): r for r in csv.DictReader(source)}
        for sdk, competitors in LIBRARIES.items():
            with self.subTest(sdk=sdk):
                header, *rows = docs.tables[sdk][0]
                self.assertEqual(header, ["Validator", "Work", "Mixed A", "Mixed B", "Valid A", "Invalid A", "Valid B", "Invalid B"])
                labels = {"AnyVali-isValid": "AnyVali check" if sdk == "rust" else "AnyVali isValid",
                          "jsonschema-go": "jsonschema v5", "AnyVali-AOT": "AnyVali AOT",
                          "ArkType-AOT": "ArkType AOT"}
                expected = {}
                for name in ["AnyVali", *competitors]:
                    a = timings[("52502219366", sdk, name)]
                    b = timings[("52502208977", sdk, name)]
                    if name in boolean:
                        work = "Boolean"
                    elif name == "Pydantic":
                        work = "Model"
                    elif name == "AnyVali" or sdk == "js":
                        work = "Parse"
                    else:
                        work = "Validate"
                    expected[labels.get(name, name)] = [
                        work,
                        a["mixed_ns"], b["mixed_ns"], a["valid_ns"], a["invalid_ns"],
                        b["valid_ns"], b["invalid_ns"],
                    ]
                self.assertCountEqual([row[0] for row in rows], expected)
                for row in rows:
                    self.assertEqual(row[1:], expected[row[0]], row[0])

    def test_readme_links(self):
        readmes = [ROOT / "README.md", *ROOT.glob("*/README.md"), *ROOT.glob("*/*/README.md")]
        for source in readmes:
            for href in re.findall(r'\]\(([^ )]+)', source.read_text(encoding="utf-8")):
                link = urlsplit(href)
                repo = re.fullmatch(r"/BetterCorp/AnyVali/(?:blob|tree)/(?:master|[a-f0-9]{40})/(.+)", link.path)
                if link.hostname == "github.com" and repo:
                    target = ROOT / repo[1]
                elif not link.scheme and link.path:
                    self.assertNotEqual(source, ROOT / "README.md",
                                        f"Root README link breaks in package registries: {href}")
                    target = (source.parent / unquote(link.path)).resolve()
                else:
                    continue
                with self.subTest(readme=source, link=href):
                    self.assertTrue(target.exists(), href)
                    if link.fragment and target.suffix == ".md":
                        relative = target.relative_to(ROOT)
                        route = relative.parent if target.name == "README.md" else relative.with_suffix("")
                        page = DOCS / route / "index.html"
                        self.assertIn(unquote(link.fragment), Page(page).ids)

    def test_documentation_routes(self):
        # Absolute production links evade MkDocs' relative-link validation.
        roots = {"anyvali.com": SITE, "docs.anyvali.com": DOCS}
        urls = set()
        pages = {}
        for host, root in roots.items():
            for path in root.rglob("index.html"):
                page = pages[path] = Page(path)
                base = f"https://{host}/{path.relative_to(root)}"
                urls.update(urljoin(base, link) for link in page.links)
        for source in [SITE / "sitemap.xml", SITE / "llms.txt", DOCS / "llms.txt",
                       ROOT / "README.md", *ROOT.glob("*/README.md"), *ROOT.glob("*/*/README.md")]:
            urls.update(u.rstrip(".") for u in re.findall(
                r'https://(?:docs\.)?anyvali\.com[^\s)"<>]*', source.read_text(encoding="utf-8")))
        for href in sorted(urls):
            url = urlsplit(href)
            if url.hostname not in roots:
                continue
            with self.subTest(link=href):
                target = roots[url.hostname] / unquote(url.path).lstrip("/")
                if target.is_dir():
                    target /= "index.html"
                self.assertTrue(target.is_file(), href)
                if url.fragment and target in pages:
                    self.assertIn(unquote(url.fragment), pages[target].ids, href)
