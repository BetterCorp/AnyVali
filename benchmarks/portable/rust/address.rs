use serde_json::{json, Value};
use std::time::Instant;

fn main() {
    let doc: Value = serde_json::from_str(include_str!("../address.json")).unwrap();
    let (schema, ctx) = anyvali::import_value(&doc).unwrap();
    let good = json!({"name":"User","city":"Durban","postcode":"4001","extra":true});
    let mut bad = good.clone();
    bad["postcode"] = json!("X");
    let parse = |input: &Value| schema.safe_parse_with_context(input, &ctx).success;
    assert!(parse(&good) && !parse(&bad));
    for _ in 0..6 {
        let start = Instant::now();
        let count = (0..10000).filter(|i| parse(if i % 2 == 0 { &good } else { &bad })).count();
        let elapsed = start.elapsed();
        assert_eq!(count, 5000);
        println!("ns {}", elapsed.as_nanos());
    }
}
