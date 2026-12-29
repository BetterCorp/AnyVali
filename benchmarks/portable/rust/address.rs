use serde_json::Value;
use std::time::Instant;

fn main() {
    let doc: Value = serde_json::from_str(include_str!("../address.json")).unwrap();
    let (schema, ctx) = anyvali::import_value(&doc).unwrap();
    let rules: Value = serde_json::from_str(include_str!("../address.schema.json")).unwrap();
    let reference = jsonschema::validator_for(&rules).unwrap();
    let cases: Vec<Value> = serde_json::from_str(include_str!("../cases.json")).unwrap();
    let native = |x: &Value| schema.safe_parse_with_context(x, &ctx).success;
    let decision = |x: &Value| schema.is_valid_with_context(x, &ctx);
    let other = |x: &Value| reference.is_valid(x);
    let mut checks: [(&str, &dyn Fn(&Value) -> bool); 3] = [
        ("AnyVali", &native),
        ("AnyVali-isValid", &decision),
        ("jsonschema-rs", &other),
    ];
    for (name, check) in checks {
        for (i, x) in cases.iter().enumerate() {
            assert_eq!(check(x), i % 2 == 0, "{name} failed case {i}");
        }
    }
    for _ in 0..6 {
        for (name, check) in checks {
            for (mode, expected) in [("valid", 5000), ("invalid", 0), ("mixed", 2500)] {
                let inputs: Vec<_> = cases
                    .iter()
                    .enumerate()
                    .filter(|(i, _)| mode == "mixed" || (i % 2 == 0) == (mode == "valid"))
                    .map(|(_, x)| x)
                    .collect();
                let start = Instant::now();
                let count = (0..5000)
                    .filter(|i| check(inputs[i % inputs.len()]))
                    .count();
                let elapsed = start.elapsed();
                assert_eq!(count, expected);
                println!("ns {name} {mode} {}", elapsed.as_nanos());
            }
        }
        checks.reverse();
    }
}
