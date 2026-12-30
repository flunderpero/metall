package main

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"os"
)

const (
	orderCount     = 64
	decodePasses   = 6000
	encodePasses   = 6000
	bulkOrderCount = 40000
	bulkPasses     = 10
	valueCount     = 10000
	numbersPasses  = 2000
	stringsPasses  = 300
)

var names = []string{
	"Ada", "Main Street 12", "Copenhagen", "Garden chair, oak, foldable",
	"SKU-20394-B", "Grace Hopper", "Zürich", "Warranty extension for two years",
}

// phrases are parts of the texts, already escaped for JSON.
var phrases = []string{
	"the quick brown fox jumps over the lazy dog", "please leave the parcel with a neighbour",
	"schöne Grüße aus Österreich", "delivered between nine and noon", "call first", "日本語",
	"the \\\"old\\\" gate", "first line\\nsecond line",
}

var state uint32 = 1

// next returns pseudo-random numbers from 0 to 32767, the same in every language.
func next() int64 {
	state = state*1103515245 + 12345
	return int64((state >> 16) & 0x7fff)
}

func nextName() string { return names[next()&7] }

func writeOrder(w *bytes.Buffer) {
	id := next() * next()
	customer := nextName()
	street := nextName()
	city := nextName()
	zip := next()
	fmt.Fprintf(w, `{"id":%d,"customer":"%s","status":"paid","note":null,`, id, customer)
	fmt.Fprintf(w, `"address":{"street":"%s","city":"%s","zip":%d},"items":[`, street, city, zip)
	itemCount := 1 + next()%10
	for i := range itemCount {
		if i > 0 {
			w.WriteString(",")
		}
		sku := nextName()
		quantity := next() % 100
		price := next()
		cents := 11 + next()%89
		gift := next()%2 == 1
		fmt.Fprintf(w, `{"sku":"%s","quantity":%d,"price":%d.%d,"gift":%t}`, sku, quantity, price, cents, gift)
	}
	w.WriteString("]}")
}

func makeOrders() [][]byte {
	orders := make([][]byte, orderCount)
	for i := range orders {
		var w bytes.Buffer
		writeOrder(&w)
		orders[i] = w.Bytes()
	}
	return orders
}

// decode returns a tree of values. Every number in it is a float64.
func decode(data []byte) any {
	var v any
	check(json.Unmarshal(data, &v))
	return v
}

// checkOrder returns a number that depends on some values of an order.
func checkOrder(order any) int64 {
	o := order.(map[string]any)
	id := o["id"].(float64)
	customer := o["customer"].(string)
	zip := o["address"].(map[string]any)["zip"].(float64)
	price := o["items"].([]any)[0].(map[string]any)["price"].(float64)
	return int64(id) + int64(len(customer)) + int64(zip) + int64(price)
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// This uses the second version of encoding/json, because it is faster than the first.
func main() {
	mode := "decode"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	var sum int64
	switch mode {
	case "decode":
		orders := makeOrders()
		for range decodePasses {
			for _, text := range orders {
				sum += checkOrder(decode(text))
			}
		}
		fmt.Println(sum)
	case "encode":
		var orders []any
		for _, text := range makeOrders() {
			orders = append(orders, decode(text))
		}
		var w bytes.Buffer
		for range encodePasses {
			for _, order := range orders {
				w.Reset()
				check(json.MarshalWrite(&w, order))
				sum += int64(w.Len())
			}
		}
		// The names of an object have another order in every language, so this sum ignores it.
		var total int64
		for _, order := range orders {
			text, err := json.Marshal(order)
			check(err)
			for _, b := range text {
				total += int64(b)
			}
		}
		fmt.Println(sum, total)
	case "bulk":
		var w bytes.Buffer
		w.WriteString("[")
		for i := range bulkOrderCount {
			if i > 0 {
				w.WriteString(",")
			}
			writeOrder(&w)
		}
		w.WriteString("]")
		for pass := range bulkPasses {
			orders := decode(w.Bytes()).([]any)
			sum += checkOrder(orders[pass])
			sum += checkOrder(orders[bulkOrderCount-1-pass])
		}
		fmt.Println(w.Len(), sum)
	case "numbers":
		var w bytes.Buffer
		w.WriteString("[")
		for i := range valueCount {
			if i > 0 {
				w.WriteString(",")
			}
			if next()%2 == 1 {
				w.WriteString("-")
			}
			if i%2 == 0 {
				fmt.Fprintf(&w, "%d", next()*next())
			} else {
				fmt.Fprintf(&w, "%d.%d", next(), next())
			}
		}
		w.WriteString("]")
		total := 0.0
		for range numbersPasses {
			for _, number := range decode(w.Bytes()).([]any) {
				total += number.(float64)
			}
		}
		fmt.Println(w.Len(), int64(total))
	case "strings":
		var w bytes.Buffer
		w.WriteString("[")
		for i := range valueCount {
			if i > 0 {
				w.WriteString(",")
			}
			w.WriteString(`"`)
			for range 1 + next()%8 {
				w.WriteString(phrases[next()&7])
				w.WriteString(". ")
			}
			w.WriteString(`"`)
		}
		w.WriteString("]")
		for range stringsPasses {
			for _, text := range decode(w.Bytes()).([]any) {
				s := text.(string)
				sum += int64(len(s)) + int64(s[len(s)/2])
			}
		}
		fmt.Println(w.Len(), sum)
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n", mode)
		os.Exit(1)
	}
}
