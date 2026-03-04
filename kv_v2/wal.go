package kvv2

import (
	"bufio"
	"os"
)

type WAL struct {
	file   *os.File
	writer *bufio.Writer
}

func NewWAL(path string) *WAL {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)

	if err != nil {
		panic(err)
	}

	return &WAL{
		file:   f,
		writer: bufio.NewWriter(f),
	}
}

func (w *WAL) Append(key, value string) {
	WriteRecord(w.writer, key, value)
}

func (w *WAL) Sync() {
	w.writer.Flush()
	w.file.Sync()
}
