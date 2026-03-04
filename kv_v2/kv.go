package kvv2

import "sync"

type KV struct {
	data map[string]string
	wal  *WAL
	mu   sync.RWMutex
}

func NewKV(walPath string) *KV {
	kv := &KV{
		data: map[string]string{},
		wal:  NewWAL(walPath),
	}

	kv.replay()

	return kv
}

func (kv *KV) Set(key, value string) {

	kv.mu.Lock()
	defer kv.mu.Unlock()

	kv.wal.Append(key, value)

	kv.data[key] = value
}

func (kv *KV) Get(key string) (string, bool) {

	kv.mu.RLock()
	defer kv.mu.RUnlock()

	val, ok := kv.data[key]
	return val, ok
}

func (kv *KV) Sync() {

	kv.wal.Sync()
}

func (kv *KV) replay() {

	kv.wal.file.Seek(0, 0)

	for {

		key, val, err := ReadRecord(kv.wal.file)

		if err != nil {
			break
		}

		kv.data[key] = val
	}
}
