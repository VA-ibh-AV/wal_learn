package main

import (
	"os"
	"strconv"
	"testing"
)

func BenchmarkKVSet(b *testing.B) {
	kv := NewKV("test.db")
	defer os.Remove("test.db")

	for i := 0; b.Loop(); i++ {
		key := strconv.Itoa(i)
		kv.Set(key, "value")
	}

}

func BenchmarkKVSetParallel(b *testing.B) {

	kv := NewKV("test.db")
	defer os.Remove("test.db")

	b.RunParallel(func(pb *testing.PB) {

		i := 0

		for pb.Next() {
			kv.Set(strconv.Itoa(i), "value")
			i++
		}

	})
}
