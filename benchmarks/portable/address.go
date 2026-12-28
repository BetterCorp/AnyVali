package main

import (
	"fmt"
	v "github.com/BetterCorp/AnyVali/sdk/go"
	"os"
	"time"
)

func main() {
	data, err := os.ReadFile("../../benchmarks/portable/address.json")
	if err != nil {
		panic(err)
	}
	schema, err := v.ImportJSON(data)
	if err != nil {
		panic(err)
	}
	inputs := []map[string]any{
		{"name": "User", "city": "Durban", "postcode": "4001", "extra": true},
		{"name": "User", "city": "Durban", "postcode": "X", "extra": true},
	}
	if !schema.SafeParse(inputs[0]).Success || schema.SafeParse(inputs[1]).Success {
		panic("unexpected result")
	}
	for j := 0; j < 6; j++ {
		count := 0
		start := time.Now()
		for i := 0; i < 10000; i++ {
			if schema.SafeParse(inputs[i%2]).Success {
				count++
			}
		}
		elapsed := time.Since(start)
		if count != 5000 {
			panic("unexpected count")
		}
		fmt.Println("ns", elapsed.Nanoseconds())
	}
}
