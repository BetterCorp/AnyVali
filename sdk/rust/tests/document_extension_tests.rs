use serde_json::json;

#[test]
fn document_extension_criticality() {
    for namespace in ["vendor", "rust", "default"] {
        let mut doc = json!({"anyvaliVersion": "1.0", "schemaVersion": "1.1", "root": {"kind": "string"}, "extensions": {}});
        doc["extensions"][namespace] = json!({"_criticality": "semantic"});
        let result = anyvali::import_value(&doc);
        assert!(matches!(result, Err(ref e) if e.contains("unsupported_extension")));
        for invalid in [json!(null), json!(true), json!("unknown")] {
            doc["extensions"][namespace] = json!({"_criticality": invalid});
            assert!(anyvali::import_value(&doc).is_err());
        }
        for extension in [json!({}), json!({"_criticality": "informational"})] {
            doc["extensions"][namespace] = extension;
            assert!(anyvali::import_value(&doc).is_ok());
        }
        doc["extensions"][namespace] = json!("invalid");
        assert!(anyvali::import_value(&doc).is_err());
    }
}

#[test]
fn nested_semantic_extension_fails_closed() {
    let doc = json!({"anyvaliVersion": "1.0", "schemaVersion": "1.1", "root": {
        "kind": "array", "items": {"kind": "string", "extensions": {"vendor": {"_criticality": "semantic"}}}
    }});
    assert!(matches!(anyvali::import_value(&doc), Err(ref e) if e.contains("unsupported_extension")));
}
