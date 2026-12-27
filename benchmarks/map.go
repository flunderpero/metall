package main

import (
	"fmt"
	"os"
)

func hash(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

// The key with the number `i`. It is never 0, and no two keys are the same.
func key(i uint64) uint64 {
	return hash(i + 1)
}

func build(n uint64) map[uint64]uint64 {
	m := make(map[uint64]uint64)
	for i := uint64(0); i < n; i++ {
		m[key(i)] = i
	}
	return m
}

func hits(n uint64, ops uint64) uint64 {
	m := build(n)
	var acc uint64
	for i := uint64(0); i < ops; i++ {
		v, ok := m[key(hash(i)%n)]
		if !ok {
			panic("missing key")
		}
		acc += v
	}
	return acc
}

func main() {
	mode := "grow"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	const N uint64 = 1_000_000
	var acc uint64

	switch mode {
	case "grow":
		const rounds = 20
		for r := uint64(0); r < rounds; r++ {
			m := build(N)
			acc += m[key(r)]
		}
	case "hit":
		acc = hits(N, N*50)
	case "small":
		acc = hits(N/1000, N*200)
	case "miss":
		const ops = N * 50
		m := build(N)
		for i := uint64(0); i < ops; i++ {
			if _, ok := m[key(N+hash(i)%N)]; ok {
				acc++
			}
		}
	case "churn":
		const ops = N * 10
		m := build(N)
		for i := uint64(0); i < ops; i++ {
			k := key(i)
			if _, ok := m[k]; ok {
				delete(m, k)
				acc++
			}
			m[key(i+N)] = i
		}
		acc += uint64(len(m))
	case "iter":
		const passes = 500
		m := build(N)
		for p := 0; p < passes; p++ {
			for _, v := range m {
				acc += v
			}
		}
	case "str":
		const length = N / 10
		const ops = N * 20
		keys := make([]string, length)
		m := make(map[string]uint64)
		for i := range keys {
			keys[i] = fmt.Sprintf("key-%d", i)
			m[keys[i]] = uint64(i)
		}
		for i := uint64(0); i < ops; i++ {
			v, ok := m[keys[hash(i)%length]]
			if !ok {
				panic("missing key")
			}
			acc += v
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown mode: %s\n", mode)
		os.Exit(1)
	}
	fmt.Printf("%s: %d\n", mode, acc)
}
