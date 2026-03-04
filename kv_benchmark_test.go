package main

import (
	"os"
	"strconv"
	"testing"

	kvv1 "github.com/VA-ibh-AV/keyvalue_wal/kv_v1"
	kvv2 "github.com/VA-ibh-AV/keyvalue_wal/kv_v2"
)

const dataset = 200

func generateKeys(n int) []string {
	keys := make([]string, n)
	for i := 0; i < n; i++ {
		keys[i] = strconv.Itoa(i)
	}
	return keys
}

var keys = generateKeys(dataset)

func BenchmarkKV1Writes(b *testing.B) {

	os.Remove("kv1.db")
	kv := kvv1.NewKV("kv1.db")

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		k := keys[i%dataset]
		kv.Set(k, "value")
	}
}

func BenchmarkKV2Writes(b *testing.B) {

	os.Remove("kv2.db")
	kv := kvv2.NewKV("kv2.db")

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		k := keys[i%dataset]
		kv.Set(k, "value")
	}
}

func BenchmarkKV1Reads(b *testing.B) {

	os.Remove("kv1.db")
	kv := kvv1.NewKV("kv1.db")

	for _, k := range keys {
		kv.Set(k, "value")
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		kv.Get(keys[i%dataset])
	}
}

func BenchmarkKV2Reads(b *testing.B) {

	os.Remove("kv2.db")
	kv := kvv2.NewKV("kv2.db")

	for _, k := range keys {
		kv.Set(k, "value")
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		kv.Get(keys[i%dataset])
	}
}

func BenchmarkKV1ParallelWrites(b *testing.B) {

	os.Remove("kv1.db")
	kv := kvv1.NewKV("kv1.db")

	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {

		i := 0

		for pb.Next() {
			kv.Set(keys[i%dataset], "value")
			i++
		}

	})
}

func BenchmarkKV2ParallelWrites(b *testing.B) {

	os.Remove("kv2.db")
	kv := kvv2.NewKV("kv2.db")

	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {

		i := 0

		for pb.Next() {
			kv.Set(keys[i%dataset], "value")
			i++
		}

	})
}
