"""Object schema."""

from __future__ import annotations

from typing import Any

from ..issue_codes import INVALID_TYPE, REQUIRED, UNKNOWN_KEY
from ..types import ParseResult, UnknownKeyMode, ValidationIssue
from .string import StringSchema
from .base import BaseSchema, ValidationContext, _SENTINEL, _anyvali_type_name


class ObjectSchema(BaseSchema[dict[str, Any]]):
    """Schema for objects/dicts with named properties."""

    def __init__(
        self,
        properties: dict[str, BaseSchema],
        *,
        required: list[str] | None = None,
        unknown_keys: UnknownKeyMode | None = None,
    ) -> None:
        super().__init__()
        self._properties = dict(properties)
        # If required is None, all properties are required by default
        self._required = set(required) if required is not None else set(properties.keys())
        self._unknown_keys = unknown_keys or "strip"
        self._unknown_keys_explicit = unknown_keys is not None

        # Only immutable built-in string fields can bypass the general pipeline.
        self._string_fields = self._plan_strings()

    def _plan_strings(self) -> tuple | None:
        if self._unknown_keys != "strip":
            return None
        fields = []
        for key, field in self._properties.items():
            if (type(field) is not StringSchema or field._coercion is not None
                    or field._has_default or field._pattern is not None
                    or field._starts_with is not None or field._ends_with is not None
                    or field._includes is not None or field._format is not None):
                return None
            fields.append((key, field, key in self._required, field._min_length, field._max_length))
        return tuple(fields)

    def safe_parse(self, input: Any = _SENTINEL) -> ParseResult[dict[str, Any]]:
        # Contextual (nested or sensitive) calls still use _run_pipeline.
        fields = self._string_fields
        if (fields is None or type(input) is not dict or type(self) is not ObjectSchema
                or self._coercion is not None):
            return super().safe_parse(input)
        try:
            return self._parse_strings(input, fields)
        except RecursionError:
            # Preserve the base parser's depth guard for user-defined dict keys
            # or values with recursive comparison/length methods.
            return super().safe_parse(input)

    def _parse_strings(self, input: dict, fields: tuple) -> ParseResult[dict[str, Any]]:
        result = {}
        issues: list[ValidationIssue] = []
        for key, field, required, lower, upper in fields:
            value = input.get(key, _SENTINEL)
            if value is _SENTINEL:
                if key in input:
                    return super().safe_parse(input)
                if required:
                    issues.append(ValidationIssue(REQUIRED, f"Required field '{key}' is missing", [key], expected=key))
                continue
            if type(value) is str:
                size = len(value)
                if (lower is None or size >= lower) and (upper is None or size <= upper):
                    result[key] = value
                    continue
            # Reuse the canonical message, type and length diagnostics.
            result[key] = field._validate(value, ValidationContext(path=[key], issues=issues))
        return ParseResult(not issues, None if issues else result, issues)

    def _effective_unknown_keys(self, ctx: ValidationContext) -> UnknownKeyMode:
        if ctx.inherited_unknown_keys is not None:
            return ctx.inherited_unknown_keys  # type: ignore[return-value]
        return self._unknown_keys if self._unknown_keys_explicit else "strip"

    def _export_unknown_keys(self) -> UnknownKeyMode:
        return self._unknown_keys if self._unknown_keys_explicit else "strip"

    def _validate(self, input: Any, ctx: ValidationContext) -> Any:
        if not isinstance(input, dict):
            received = _anyvali_type_name(input)
            ctx.add_issue(INVALID_TYPE, f"Expected object, received {received}", expected="object", received=received)
            return None

        # Circular reference detection
        if not hasattr(ctx, '_seen'):
            ctx._seen = set()  # type: ignore[attr-defined]
        obj_id = id(input)
        if obj_id in ctx._seen:  # type: ignore[attr-defined]
            ctx.add_issue(INVALID_TYPE, "Circular reference detected", expected="object", received="circular")
            return None
        ctx._seen.add(obj_id)  # type: ignore[attr-defined]

        result: dict[str, Any] = {}
        mode = self._effective_unknown_keys(ctx)
        previous_inherited_unknown_keys = ctx.inherited_unknown_keys
        if mode in ("strip", "reject"):
            ctx.inherited_unknown_keys = mode

        # Validate known properties
        for key, schema in self._properties.items():
            if key in input:
                child_ctx = ctx.child(key)
                parsed = schema._run_pipeline(input[key], child_ctx)
                result[key] = parsed
            elif key in self._required:
                if schema._has_default:
                    # Apply default via pipeline
                    child_ctx = ctx.child(key)
                    parsed = schema._run_pipeline(_SENTINEL, child_ctx)
                    result[key] = parsed
                else:
                    child_ctx = ctx.child(key)
                    child_ctx.add_issue(REQUIRED, f"Required field '{key}' is missing", expected=key)
            else:
                # Optional and not present – check for defaults
                if schema._has_default:
                    child_ctx = ctx.child(key)
                    parsed = schema._run_pipeline(_SENTINEL, child_ctx)
                    result[key] = parsed

        ctx.inherited_unknown_keys = previous_inherited_unknown_keys

        # Handle unknown keys
        unknown = set(input.keys()) - set(self._properties) if mode != "strip" else None

        if unknown:
            if mode == "reject":
                for key in sorted(unknown):
                    child_ctx = ctx.child(key)
                    child_ctx.add_issue(UNKNOWN_KEY, f"Unknown key '{key}'", received=key)
            elif mode == "allow":
                for key in unknown:
                    result[key] = input[key]

        # Remove from the ancestor set now that this subtree is fully processed.
        # The guard tracks the current ancestor chain (true cycles), not every
        # object ever seen — otherwise a shared/repeated non-circular reference
        # in sibling positions would be falsely rejected as circular.
        ctx._seen.discard(obj_id)  # type: ignore[attr-defined]

        return result

    def _children(self) -> list[BaseSchema]:
        return list(self._properties.values())

    def _to_node(self) -> dict[str, Any]:
        props = {k: v._to_node() for k, v in self._properties.items()}
        node: dict[str, Any] = {
            "kind": "object",
            "properties": props,
            "required": sorted(self._required),
            "unknownKeys": self._export_unknown_keys(),
        }
        return self._add_common_node_fields(node)
