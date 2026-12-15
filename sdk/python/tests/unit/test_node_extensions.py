"""Unsupported semantic rules must never disappear during node import."""
import pytest
import anyvali as v
from anyvali.types import ValidationError


def test_nested_semantic_extension_fails_closed():
    doc = {"root": {"kind": "array", "items": {"kind": "string", "extensions": {
        "vendor": {"_criticality": "semantic"}
    }}}}
    with pytest.raises(ValidationError) as error:
        v.import_schema(doc)
    assert error.value.issues[0].code == "unsupported_extension"


def test_nested_informational_extension_remains_usable():
    doc = {"root": {"kind": "array", "items": {"kind": "string", "extensions": {
        "vendor": {"_criticality": "informational"}
    }}}}
    assert v.import_schema(doc).safe_parse(["hello"]).success
