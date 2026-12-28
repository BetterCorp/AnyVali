import json
from pathlib import Path
from time import perf_counter_ns

import anyvali
from jsonschema import Draft7Validator
from pydantic import BaseModel, Field, ValidationError


class Address(BaseModel):
    name: str = Field(min_length=2, max_length=60)
    city: str = Field(min_length=2, max_length=80)
    postcode: str = Field(min_length=4, max_length=12)


def pydantic_valid(value):
    try:
        Address.model_validate(value, strict=True)
        return True
    except ValidationError:
        return False


schema = anyvali.import_schema(json.loads(Path("address.json").read_text()))
reference = Draft7Validator(json.loads(Path("address.schema.json").read_text()))
cases = json.loads(Path("cases.json").read_text())
validators = [
    ("AnyVali", lambda x: schema.safe_parse(x).success),
    ("Pydantic", pydantic_valid),
    ("jsonschema", reference.is_valid),
]
for name, validate in validators:
    for i, value in enumerate(cases):
        if validate(value) != (i % 2 == 0):
            raise ValueError(f"{name} failed case {i}")

for _ in range(6):
    for name, validate in validators:
        for mode, samples, expected in [
            ("valid", cases[::2], 5000),
            ("invalid", cases[1::2], 0),
            ("mixed", cases, 2500),
        ]:
            start = perf_counter_ns()
            count = sum(validate(samples[i % len(samples)]) for i in range(5000))
            elapsed = perf_counter_ns() - start
            if count != expected:
                raise ValueError(f"Unexpected count from {name}")
            print("ns", name, mode, elapsed)
    validators.reverse()
