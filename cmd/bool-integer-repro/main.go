package main

import (
	"fmt"
	z "github.com/Oudwins/zog"
	"github.com/Oudwins/zog/conf"
)

func main() {
	for _, input := range []any{int(0), int(1), int64(0), int64(1), uint(0), uint(1), uint64(0), uint64(1)} {
		coerced, err := conf.DefaultCoercers.Bool(input)
		result := true
		issues := z.Bool().Parse(input, &result)
		fmt.Printf("input=%T(%v) coercer=(%v, %v) Parse=(%v, %d issues)\n", input, input, coerced, err, result, len(issues))
	}
}
