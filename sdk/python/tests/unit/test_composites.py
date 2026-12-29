"""Unit tests for composite schema types."""

from __future__ import annotations

import pytest

import anyvali as v


class TestArray:
    def test_valid(self):
        schema = v.array(v.string())
        result = schema.safe_parse(["a", "b", "c"])
        assert result.success
        assert result.data == ["a", "b", "c"]

    def test_invalid_type(self):
        schema = v.array(v.string())
        result = schema.safe_parse("not-an-array")
        assert not result.success

    def test_invalid_items(self):
        schema = v.array(v.int_())
        result = schema.safe_parse([1, "two", 3])
        assert not result.success

    def test_min_items(self):
        schema = v.array(v.string()).min_items(2)
        assert schema.safe_parse(["a", "b"]).success
        assert not schema.safe_parse(["a"]).success

    def test_max_items(self):
        schema = v.array(v.string()).max_items(2)
        assert schema.safe_parse(["a", "b"]).success
        assert not schema.safe_parse(["a", "b", "c"]).success


class TestTuple:
    def test_valid(self):
        schema = v.tuple_([v.string(), v.int_()])
        result = schema.safe_parse(["hello", 42])
        assert result.success
        assert result.data == ["hello", 42]

    def test_wrong_length(self):
        schema = v.tuple_([v.string(), v.int_()])
        assert not schema.safe_parse(["hello"]).success
        assert not schema.safe_parse(["hello", 42, "extra"]).success

    def test_invalid_type(self):
        schema = v.tuple_([v.string(), v.int_()])
        result = schema.safe_parse("not-a-tuple")
        assert not result.success


class TestObject:
    def test_valid(self):
        schema = v.object_({"name": v.string(), "age": v.int_()})
        result = schema.safe_parse({"name": "Alice", "age": 30})
        assert result.success
        assert result.data == {"name": "Alice", "age": 30}

    def test_missing_required(self):
        schema = v.object_({"name": v.string(), "age": v.int_()})
        result = schema.safe_parse({"name": "Alice"})
        assert not result.success
        assert any(i.code == v.REQUIRED for i in result.issues)

    def test_unknown_keys_strip_by_default(self):
        schema = v.object_({"name": v.string()})
        result = schema.safe_parse({"name": "Alice", "extra": 1})
        assert result.success
        assert result.data == {"name": "Alice"}

    def test_unknown_keys_reject(self):
        schema = v.object_({"name": v.string()}, unknown_keys="reject")
        result = schema.safe_parse({"name": "Alice", "extra": 1})
        assert not result.success
        assert any(i.code == v.UNKNOWN_KEY for i in result.issues)

    def test_unknown_keys_strip(self):
        schema = v.object_({"name": v.string()}, unknown_keys="strip")
        result = schema.safe_parse({"name": "Alice", "extra": 1})
        assert result.success
        assert "extra" not in result.data

    def test_unknown_keys_allow(self):
        schema = v.object_({"name": v.string()}, unknown_keys="allow")
        result = schema.safe_parse({"name": "Alice", "extra": 1})
        assert result.success
        assert result.data["extra"] == 1

    def test_parent_strip_propagates_to_nested_allow_object(self):
        schema = v.object_(
            {
                "profile": v.object_(
                    {"name": v.string()},
                    unknown_keys="allow",
                )
            },
            unknown_keys="strip",
        )
        result = schema.safe_parse({"profile": {"name": "Lorem", "role": "ipsum"}, "extra": True})
        assert result.success
        assert result.data == {"profile": {"name": "Lorem"}}

    def test_parent_reject_propagates_to_nested_allow_object(self):
        schema = v.object_(
            {
                "profile": v.object_(
                    {"name": v.string()},
                    unknown_keys="allow",
                )
            },
            unknown_keys="reject",
        )
        result = schema.safe_parse({"profile": {"name": "Lorem", "role": "ipsum"}})
        assert not result.success
        assert any(i.code == v.UNKNOWN_KEY and i.path == ["profile", "role"] for i in result.issues)

    def test_parent_allow_does_not_override_nested_strip_object(self):
        schema = v.object_(
            {
                "profile": v.object_(
                    {"name": v.string()},
                    unknown_keys="strip",
                )
            },
            unknown_keys="allow",
        )
        result = schema.safe_parse({"profile": {"name": "Lorem", "role": "ipsum"}, "extra": True})
        assert result.success
        assert result.data == {"profile": {"name": "Lorem"}, "extra": True}

    def test_optional_field(self):
        schema = v.object_(
            {"name": v.string(), "age": v.int_()},
            required=["name"],
        )
        result = schema.safe_parse({"name": "Alice"})
        assert result.success

    def test_invalid_type(self):
        schema = v.object_({"name": v.string()})
        result = schema.safe_parse("not-an-object")
        assert not result.success

    def test_recursive_schema_cyclic_input_fails_without_recursion_error(self):
        node_ref = v.ref("#/definitions/Node")
        schema = v.object_(
            {"value": v.string(), "next": node_ref},
            required=["value"],
            unknown_keys="reject",
        )
        node_ref.set_definitions({"Node": schema})

        input_value = {"value": "root"}
        input_value["next"] = input_value

        result = schema.safe_parse(input_value)
        assert not result.success


class TestRecord:
    def test_valid(self):
        schema = v.record(v.int_())
        result = schema.safe_parse({"a": 1, "b": 2})
        assert result.success
        assert result.data == {"a": 1, "b": 2}

    def test_invalid_values(self):
        schema = v.record(v.int_())
        result = schema.safe_parse({"a": 1, "b": "two"})
        assert not result.success


class TestUnion:
    def test_first_match(self):
        schema = v.union([v.string(), v.int_()])
        assert schema.safe_parse("hello").success
        assert schema.safe_parse(42).success

    def test_no_match(self):
        schema = v.union([v.string(), v.int_()])
        result = schema.safe_parse(True)
        assert not result.success
        assert result.issues[0].code == v.INVALID_UNION


class TestIntersection:
    def test_both_pass(self):
        s1 = v.object_({"name": v.string()}, unknown_keys="allow")
        s2 = v.object_({"age": v.int_()}, unknown_keys="allow")
        schema = v.intersection([s1, s2])
        result = schema.safe_parse({"name": "Alice", "age": 30})
        assert result.success


class TestOptional:
    def test_present_value(self):
        schema = v.optional(v.string())
        result = schema.safe_parse("hello")
        assert result.success
        assert result.data == "hello"

    def test_rejects_wrong_type(self):
        schema = v.optional(v.string())
        result = schema.safe_parse(42)
        assert not result.success


class TestNullable:
    def test_null_value(self):
        schema = v.nullable(v.string())
        result = schema.safe_parse(None)
        assert result.success
        assert result.data is None

    def test_valid_value(self):
        schema = v.nullable(v.string())
        result = schema.safe_parse("hello")
        assert result.success

    def test_invalid_value(self):
        schema = v.nullable(v.string())
        result = schema.safe_parse(42)
        assert not result.success


def test_string_fields_match_general_object_pipeline():
    from anyvali.schemas.base import BaseSchema

    schema = v.object_({
        "name": v.string().min_length(2).max_length(3),
        "city": v.string().min_length(1),
        "optional": v.string(),
    }, required=["name", "city"])
    for value in [
        {}, {"name": "😀", "city": None}, {"name": "😀a", "city": "x", "extra": 1},
        {"name": "abcd", "city": "", "optional": 42}, {"city": "x"}, None,
    ]:
        assert schema.safe_parse(value) == BaseSchema.safe_parse(schema, value)


def test_complex_string_fields_still_use_pipeline():
    schema = v.object_({"x": v.string().starts_with("a"), "y": v.string().default("b")})
    assert not schema.safe_parse({"x": "b"}).success
    assert schema.parse({"x": "a"}) == {"x": "a", "y": "b"}


def test_string_field_subclass_uses_custom_validation():
    from anyvali.schemas.string import StringSchema

    class Upper(StringSchema):
        def _validate(self, input, ctx):
            return super()._validate(input, ctx).upper()

    assert v.object_({"x": Upper()}).parse({"x": "a"}) == {"x": "A"}
    strict = v.object_({"x": v.string()}, unknown_keys="reject")
    assert not strict.safe_parse({"x": "a", "extra": 1}).success


def test_string_subclass_survives_object_parsing():
    class Label(str):
        pass

    schema = v.object_({"name": v.string().min_length(2)})
    label = Label("test")
    assert schema.parse({"name": label})["name"] is label
    assert not schema.safe_parse({"name": Label("x")}).success


def test_safe_parse_contains_recursion_in_string_subclass():
    class RecursiveLabel(str):
        def __len__(self):
            return len(self)

    schema = v.object_({"name": v.string().min_length(1)})
    result = schema.safe_parse({"name": RecursiveLabel("Ada")})
    assert not result.success
    assert result.issues[0].code == "too_deep"
    assert schema.parse({"name": "Ada"}) == {"name": "Ada"}
