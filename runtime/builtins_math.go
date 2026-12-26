package runtime

import (
	"fmt"
	"math"
)

// mathModule groups the numeric natives under the global `Math`.
// To add one, add it to this list.
func mathModule() *NativeModule {
	return newNativeModule("Math",
		map[string]any{
			"pi": math.Pi,
		},
		mathUnary("floor", math.Floor),
		mathUnary("sqrt", math.Sqrt),
		mathBinary("pow", math.Pow),
	)
}

// mathUnary adapts a Go function of one float64 into a native
func mathUnary(name string, fn func(x float64) float64) *NativeFunction {
	return mathFunction(name, 1, func(n []float64) float64 { return fn(n[0]) })
}

// mathBinary adapts a Go function of two float64s into a native
func mathBinary(name string, fn func(x, y float64) float64) *NativeFunction {
	return mathFunction(name, 2, func(n []float64) float64 { return fn(n[0], n[1]) })
}

// mathFunction builds a native that requires every argument to be a number and
// the result to be finite.
func mathFunction(name string, arity int, fn func(n []float64) float64) *NativeFunction {
	return &NativeFunction{name: name, arity: arity, fn: func(args []any) (any, error) {
		nums := make([]float64, len(args))
		for i, arg := range args {
			n, ok := toFloat64(arg)
			if !ok {
				return nil, fmt.Errorf("Math.%s: argument %d must be a number.", name, i+1)
			}
			nums[i] = n
		}

		result := fn(nums)

		// ensure the result is finite and return error instead of NaN
		if math.IsNaN(result) || math.IsInf(result, 0) {
			return nil, fmt.Errorf("Math.%s: result is undefined or out of range.", name)
		}
		return result, nil
	}}
}
