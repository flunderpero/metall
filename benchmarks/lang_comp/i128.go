package main

import (
	"fmt"
	"math/bits"
	"os"
)

// Go has no 128-bit integer, so this is the idiomatic stand-in: a pair of
// uint64 driven by math/bits, which the compiler lowers to add-with-carry and
// widening-multiply instructions.
type u128 struct{ hi, lo uint64 }

func add(a, b u128) u128 {
	lo, carry := bits.Add64(a.lo, b.lo, 0)
	hi, _ := bits.Add64(a.hi, b.hi, carry)
	return u128{hi, lo}
}

func mul(a, b u128) u128 {
	hi, lo := bits.Mul64(a.lo, b.lo)
	return u128{hi + a.hi*b.lo + a.lo*b.hi, lo}
}

// divU64 divides by a value that fits in 64 bits, which is all this benchmark
// needs. bits.Div64 requires the high word to be below the divisor, hence the
// two-step form.
func divU64(a u128, d uint64) u128 {
	if a.hi < d {
		q, _ := bits.Div64(a.hi, a.lo, d)
		return u128{0, q}
	}
	qhi, r := bits.Div64(0, a.hi, d)
	qlo, _ := bits.Div64(r, a.lo, d)
	return u128{qhi, qlo}
}

func main() {
	mode := "add"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	const addN, mulN, divN = 500000000, 300000000, 5000000
	var acc u128
	switch mode {
	case "add":
		for i := uint64(0); i < addN; i++ {
			v := acc.lo ^ i
			acc = add(acc, u128{v, v})
		}
	case "mul":
		acc = u128{0, 1}
		for i := uint64(0); i < mulN; i++ {
			v := acc.lo ^ i
			acc = mul(acc, u128{0, v | 1})
		}
	case "div":
		big := u128{^uint64(0), ^uint64(0)}
		for i := uint64(0); i < divN; i++ {
			v := acc.lo ^ i
			acc = add(acc, divU64(big, v|1))
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n", mode)
		os.Exit(1)
	}
	fmt.Printf("%d:%d\n", acc.hi, acc.lo)
}
