package kvv1

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

type KV struct {
	data map[string]string
	wal  *os.File
	mu   sync.RWMutex
}

func NewKV(path string) *KV {
	f, _ := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)

	kv := &KV{
		data: make(map[string]string),
		wal:  f,
	}

	kv.replay()

	return kv
}

func (kv *KV) replay() {
	kv.wal.Seek(0, 0)

	scanner := bufio.NewScanner(kv.wal)

	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), " ")

		if parts[0] == "SET" {
			key := parts[1]
			value := parts[2]

			kv.data[key] = value
		}
	}
}

func (kv *KV) Set(key, value string) {

	kv.mu.Lock()

	defer kv.mu.Unlock()

	record := fmt.Sprintf("SET %s %s \n", key, value)

	kv.wal.WriteString(record)
	kv.wal.Sync()

	kv.data[key] = value
}

func (kv *KV) Get(key string) (string, bool) {

	kv.mu.RLock()
	defer kv.mu.RUnlock()
	val, ok := kv.data[key]
	return val, ok
}
