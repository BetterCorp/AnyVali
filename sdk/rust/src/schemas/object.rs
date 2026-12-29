use indexmap::IndexMap;
use serde_json::{json, Value};

use crate::issue_codes::*;
use crate::schema::{
    add_metadata_to_node, build_describe_metadata, merge_metadata, reserved_metadata_keys,
    validate_metadata_keys, DescribeOpts, ParseContext, Schema,
};
use crate::types::{value_type_name, PathSegment, UnknownKeyMode, ValidationIssue};

/// A field definition in an object schema.
#[derive(Debug, Clone)]
pub struct ObjectField {
    pub schema: Box<dyn Schema>,
    pub default_value: Option<Value>,
}

/// Schema for object validation.
#[derive(Debug, Clone)]
pub struct ObjectSchema {
    pub properties: IndexMap<String, ObjectField>,
    pub required: Vec<String>,
    pub unknown_keys: UnknownKeyMode,
    pub unknown_keys_explicit: bool,
    pub metadata: Option<Value>,
}

impl ObjectSchema {
    pub fn new() -> Self {
        ObjectSchema {
            properties: IndexMap::new(),
            required: Vec::new(),
            unknown_keys: UnknownKeyMode::Strip,
            unknown_keys_explicit: false,
            metadata: None,
        }
    }

    pub fn field(mut self, name: &str, schema: Box<dyn Schema>) -> Self {
        self.properties.insert(
            name.to_string(),
            ObjectField {
                schema,
                default_value: None,
            },
        );
        self
    }

    pub fn field_with_default(
        mut self,
        name: &str,
        schema: Box<dyn Schema>,
        default: Value,
    ) -> Self {
        self.properties.insert(
            name.to_string(),
            ObjectField {
                schema,
                default_value: Some(default),
            },
        );
        self
    }

    pub fn required(mut self, fields: Vec<&str>) -> Self {
        self.required = fields.iter().map(|s| s.to_string()).collect();
        self
    }

    pub fn unknown_keys(mut self, mode: UnknownKeyMode) -> Self {
        self.unknown_keys = mode;
        self.unknown_keys_explicit = true;
        self
    }

    fn effective_unknown_keys(&self, ctx: &ParseContext) -> UnknownKeyMode {
        if let Some(mode) = ctx.inherited_unknown_keys {
            return mode;
        }
        if self.unknown_keys_explicit {
            self.unknown_keys
        } else {
            UnknownKeyMode::Strip
        }
    }

    fn export_unknown_keys(&self) -> UnknownKeyMode {
        if self.unknown_keys_explicit {
            self.unknown_keys
        } else {
            UnknownKeyMode::Strip
        }
    }

    pub fn describe(mut self, description: &str, opts: Option<&DescribeOpts>) -> Self {
        let new_meta = build_describe_metadata(description, opts);
        match &mut self.metadata {
            Some(existing) => merge_metadata(existing, &new_meta),
            None => self.metadata = Some(new_meta),
        }
        self
    }

    pub fn with_metadata(mut self, meta: Value, replace: bool) -> Self {
        validate_metadata_keys(&meta);
        if replace {
            let reserved = reserved_metadata_keys();
            let mut preserved = serde_json::Map::new();
            if let Some(Value::Object(existing)) = &self.metadata {
                for (k, v) in existing {
                    if reserved.contains(k.as_str()) {
                        preserved.insert(k.clone(), v.clone());
                    }
                }
            }
            if let Value::Object(new_map) = &meta {
                for (k, v) in new_map {
                    preserved.insert(k.clone(), v.clone());
                }
            }
            self.metadata = Some(Value::Object(preserved));
        } else {
            match &mut self.metadata {
                Some(existing) => merge_metadata(existing, &meta),
                None => self.metadata = Some(meta),
            }
        }
        self
    }
}

impl Default for ObjectSchema {
    fn default() -> Self {
        Self::new()
    }
}

impl Schema for ObjectSchema {
    fn kind(&self) -> &str {
        "object"
    }

    fn is_valid_with_context(&self, input: &Value, ctx: &ParseContext) -> bool {
        let Some(obj) = input.as_object() else { return false };
        if self.effective_unknown_keys(ctx) != UnknownKeyMode::Strip
            || (!self.unknown_keys_explicit && ctx.inherited_unknown_keys.is_none())
        {
            return self.parse_value(input, &[], ctx).is_ok();
        }
        for (name, field) in &self.properties {
            let value = obj.get(name)
                .or(field.default_value.as_ref())
                .or_else(|| field.schema.default_value());
            let Some(value) = value else {
                if self.required.contains(name) {
                    return false;
                }
                continue;
            };
            match field.schema.accepts_unchanged(value) {
                Some(true) => {}
                Some(false) => return false,
                None => return self.parse_value(input, &[], ctx).is_ok(),
            }
        }
        true
    }

    fn parse_value(
        &self,
        input: &Value,
        path: &[PathSegment],
        ctx: &ParseContext,
    ) -> Result<Value, Vec<ValidationIssue>> {
        let obj = match input {
            Value::Object(o) => o,
            other => {
                return Err(vec![ValidationIssue {
                    code: INVALID_TYPE.to_string(),
                    path: path.to_vec(),
                    expected: "object".to_string(),
                    received: value_type_name(other).to_string(),
                    meta: None,
                }]);
            }
        };

        let mut issues = Vec::new();
        let mut result = serde_json::Map::with_capacity(obj.len().min(self.properties.len()));
        let mode = self.effective_unknown_keys(ctx);
        let inherited = std::cell::OnceCell::new();
        let child_context = || {
            if mode == UnknownKeyMode::Allow || ctx.inherited_unknown_keys == Some(mode) {
                return ctx;
            }
            inherited.get_or_init(|| {
                let mut child = ctx.clone();
                child.inherited_unknown_keys = Some(mode);
                child
            })
        };

        for (field_name, field_def) in &self.properties {
            let field_path = || {
                let mut segments = path.to_vec();
                segments.push(PathSegment::Key(field_name.clone()));
                segments
            };
            if let Some(value) = obj.get(field_name) {
                if field_def.schema.accepts_unchanged(value) == Some(true) {
                    if issues.is_empty() {
                        result.insert(field_name.clone(), value.clone());
                    }
                    continue;
                }
                match field_def.schema.parse_value(value, &field_path(), child_context()) {
                    Ok(v) if issues.is_empty() => {
                        result.insert(field_name.clone(), v);
                    }
                    Ok(_) => {}
                    Err(mut errs) => issues.append(&mut errs),
                }
            } else if let Some(default) = field_def
                .default_value
                .as_ref()
                .or_else(|| field_def.schema.default_value())
            {
                // Field absent, has default - apply default then validate
                let field_path = field_path();
                match field_def.schema.parse_value(default, &field_path, child_context()) {
                    Ok(v) => {
                        result.insert(field_name.clone(), v);
                    }
                    Err(_) => {
                        // Default is invalid
                        issues.push(ValidationIssue {
                            code: crate::issue_codes::DEFAULT_INVALID.to_string(),
                            path: field_path,
                            expected: format_default_expected(&field_def.schema, default),
                            received: format_default_received(default),
                            meta: None,
                        });
                    }
                }
            } else if self.required.contains(field_name) {
                // Required but missing
                issues.push(ValidationIssue {
                    code: REQUIRED.to_string(),
                    path: field_path(),
                    expected: field_def.schema.kind().to_string(),
                    received: "undefined".to_string(),
                    meta: None,
                });
            }
            // else: optional and absent, skip
        }

        // Implicit root mode rejects multiple unknown keys. Explicit and
        // inherited strip modes can discard extras without scanning the input.
        let implicit = ctx.inherited_unknown_keys.is_none() && !self.unknown_keys_explicit;
        if implicit || mode != UnknownKeyMode::Strip {
            let mut extras = obj.iter().filter(|(key, _)| !self.properties.contains_key(*key));
            let first = extras.next();
            let second = extras.next();
            if !implicit || second.is_some() {
                for (key, value) in first.into_iter().chain(second).chain(extras) {
                    if mode == UnknownKeyMode::Allow {
                        if issues.is_empty() {
                            result.insert(key.clone(), value.clone());
                        }
                    } else {
                        let mut key_path = path.to_vec();
                        key_path.push(PathSegment::Key(key.clone()));
                        issues.push(ValidationIssue {
                            code: UNKNOWN_KEY.to_string(),
                            path: key_path,
                            expected: "undefined".to_string(),
                            received: key.clone(),
                            meta: None,
                        });
                    }
                }
            }
        }

        if issues.is_empty() {
            Ok(Value::Object(result))
        } else {
            Err(issues)
        }
    }

    fn export_node(&self) -> Value {
        let mut props = json!({});
        for (name, field) in &self.properties {
            let mut node = field.schema.export_node();
            if let Some(default) = field
                .default_value
                .as_ref()
                .or_else(|| field.schema.default_value())
            {
                node.as_object_mut()
                    .unwrap()
                    .insert("default".to_string(), default.clone());
            }
            props.as_object_mut().unwrap().insert(name.clone(), node);
        }

        let mut node = json!({
            "kind": "object",
            "properties": props,
            "required": self.required,
        });

        let mode_str = match self.export_unknown_keys() {
            UnknownKeyMode::Reject => "reject",
            UnknownKeyMode::Strip => "strip",
            UnknownKeyMode::Allow => "allow",
        };
        node.as_object_mut()
            .unwrap()
            .insert("unknownKeys".to_string(), json!(mode_str));

        add_metadata_to_node(&mut node, &self.metadata);
        node
    }
}

/// Extract the constraint value from a schema for default_invalid reporting.
fn format_default_expected(schema: &Box<dyn Schema>, _default: &Value) -> String {
    // Look at the exported node to find the first constraint
    let node = schema.export_node();
    if let Some(obj) = node.as_object() {
        // Check min, max, minLength, maxLength
        for key in &["min", "max", "minLength", "maxLength"] {
            if let Some(v) = obj.get(*key) {
                return format_constraint_value(v);
            }
        }
    }
    schema.kind().to_string()
}

fn format_default_received(default: &Value) -> String {
    match default {
        Value::Number(n) => {
            let f = n.as_f64().unwrap();
            if f.fract() == 0.0 {
                format!("{}", f as i64)
            } else {
                format!("{}", f)
            }
        }
        Value::String(s) => s.clone(),
        Value::Bool(b) => b.to_string(),
        Value::Null => "null".to_string(),
        other => other.to_string(),
    }
}

fn format_constraint_value(v: &Value) -> String {
    match v {
        Value::Number(n) => {
            let f = n.as_f64().unwrap();
            if f.fract() == 0.0 {
                format!("{}", f as i64)
            } else {
                format!("{}", f)
            }
        }
        other => other.to_string(),
    }
}
