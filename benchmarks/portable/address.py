import json
from time import perf_counter_ns

import anyvali

with open("address.json", encoding="utf-8") as source:
    schema = anyvali.import_schema(json.load(source))
good = dict(name="User", city="Durban", postcode="4001", extra=True)
bad = dict(good, postcode="X")
if not schema.safe_parse(good).success or schema.safe_parse(bad).success:
    raise ValueError("Unexpected result")
for _ in range(6):
    start = perf_counter_ns()
    count = sum(schema.safe_parse(bad if i % 2 else good).success for i in range(10000))
    elapsed = perf_counter_ns() - start
    if count != 5000:
        raise ValueError("Unexpected count")
    print("ns", elapsed)
