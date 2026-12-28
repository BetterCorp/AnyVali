package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	v "github.com/BetterCorp/AnyVali/sdk/go"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

func read(name string) []byte {
	data, err := os.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}
func main() {
	schema, err := v.ImportJSON(read("address.json"))
	if err != nil {
		panic(err)
	}
	reference, err := jsonschema.CompileString("address.schema.json", string(read("address.schema.json")))
	if err != nil {
		panic(err)
	}
	var inputs []map[string]any
	if err = json.Unmarshal(read("cases.json"), &inputs); err != nil {
		panic(err)
	}
	validators := []struct {
		name  string
		valid func(map[string]any) bool
	}{
		{"AnyVali", func(x map[string]any) bool { return schema.SafeParse(x).Success }},
		{"jsonschema-go", func(x map[string]any) bool { return reference.Validate(x) == nil }},
	}
	for _, v := range validators {
		for i, x := range inputs {
			if v.valid(x) != (i%2 == 0) {
				panic(fmt.Sprintf("%s failed case %d", v.name, i))
			}
		}
	}
	for round := 0; round < 6; round++ {
		for _, v := range validators {
			for mode, name := range []string{"valid", "invalid", "mixed"} {
				var samples []map[string]any
				for i, x := range inputs {
					if mode == 2 || i%2 == mode {
						samples = append(samples, x)
					}
				}
				count := 0
				start := time.Now()
				for i := 0; i < 5000; i++ {
					if v.valid(samples[i%len(samples)]) {
						count++
					}
				}
				elapsed := time.Since(start)
				if count != [3]int{5000, 0, 2500}[mode] {
					panic(v.name)
				}
				fmt.Println("ns", v.name, name, elapsed.Nanoseconds())
			}
		}
		validators[0], validators[1] = validators[1], validators[0]
	}
}
