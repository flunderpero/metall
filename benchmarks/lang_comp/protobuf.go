package main

import (
	"fmt"
	"os"

	"github.com/flunderpero/metall/benchmarks/lang_comp/protobuf/gopb"
)

const (
	orderCount   = 64
	encodePasses = 40000
	decodePasses = 20000
	packedLen    = 1000
	packedPasses = 20000
)

var names = []string{
	"Ada", "Main Street 12", "Copenhagen", "Garden chair, oak, foldable",
	"SKU-20394-B", "Grace Hopper", "Zürich", "Warranty extension for two years",
}

var state uint32 = 1

// next returns pseudo-random numbers from 0 to 32767, the same in every language.
func next() int64 {
	state = state*1103515245 + 12345
	return int64((state >> 16) & 0x7fff)
}

func nextName() string { return names[next()&7] }

func makeOrder() *gopb.Order {
	o := &gopb.Order{}
	o.Id = next() * next()
	o.Customer = nextName()
	o.Status = gopb.Status(next() % 3)
	o.Address = &gopb.Address{}
	o.Address.Street = nextName()
	o.Address.City = nextName()
	o.Address.Zip = int32(next())
	itemCount := 1 + next()%10
	for range itemCount {
		item := &gopb.Item{}
		item.Sku = nextName()
		item.Quantity = int32(next() % 100)
		item.PriceCents = next() * next()
		item.Weight = float64(next()) / 8.0
		item.Gift = next()%2 == 1
		o.Items = append(o.Items, item)
	}
	o.CreatedAt = uint64(next() * next() * next())
	o.TimeZone = int32(next()%1440 - 720)
	o.Signature = make([]byte, 32)
	for i := range o.Signature {
		o.Signature[i] = byte(next())
	}
	return o
}

func makeSeries() *gopb.Series {
	s := &gopb.Series{}
	for range packedLen {
		s.Deltas = append(s.Deltas, int32(next()))
		s.Ids = append(s.Ids, uint64(next()*next()))
		s.Values = append(s.Values, float64(next())/8.0)
		s.Flags = append(s.Flags, uint32(next()*next()))
	}
	return s
}

func checksum(data []byte) uint64 {
	var sum uint64
	for i, b := range data {
		sum += uint64(b) * uint64(i%251+1)
	}
	return sum
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// This uses vtprotobuf. A decoded message holds views into the input and goes
// back to a pool.
func main() {
	mode := "encode"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	buf := make([]byte, 65536)
	var sum int64
	switch mode {
	case "encode":
		orders := make([]*gopb.Order, orderCount)
		for i := range orders {
			orders[i] = makeOrder()
		}
		for range encodePasses {
			for _, o := range orders {
				n, err := o.MarshalToSizedBufferVT(buf[:o.SizeVT()])
				check(err)
				sum += int64(n) + int64(buf[n-1])
			}
		}
		var all []byte
		for _, o := range orders {
			data, err := o.MarshalVT()
			check(err)
			all = append(all, data...)
		}
		fmt.Println(sum, checksum(all))
	case "decode":
		messages := make([][]byte, orderCount)
		for i := range messages {
			data, err := makeOrder().MarshalVT()
			check(err)
			messages[i] = data
		}
		for range decodePasses {
			for _, data := range messages {
				o := gopb.OrderFromVTPool()
				check(o.UnmarshalVTUnsafe(data))
				last := o.Items[len(o.Items)-1]
				sum += o.Id + int64(len(o.Customer)) + int64(o.Address.Zip)
				sum += int64(len(o.Items)) + last.PriceCents + int64(o.Signature[31])
				o.ReturnToVTPool()
			}
		}
		fmt.Println(sum)
	case "packed":
		s := makeSeries()
		n := 0
		for range packedPasses {
			var err error
			n, err = s.MarshalToSizedBufferVT(buf[:s.SizeVT()])
			check(err)
			d := gopb.SeriesFromVTPool()
			check(d.UnmarshalVTUnsafe(buf[:n]))
			last := len(d.Ids) - 1
			sum += int64(n) + int64(d.Deltas[last]) + int64(d.Ids[last])
			sum += int64(d.Values[last]) + int64(d.Flags[last])
			d.ReturnToVTPool()
		}
		fmt.Println(sum, checksum(buf[:n]))
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n", mode)
		os.Exit(1)
	}
}
