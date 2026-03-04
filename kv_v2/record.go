package kvv2

import (
	"encoding/binary"
	"io"
)

func WriteRecord(w io.Writer, key, value string) error {
	keyBytes := []byte(key)
	valBytes := []byte(value)

	if err := binary.Write(w, binary.LittleEndian, uint32(len(key))); err != nil {
		return err
	}

	if err := binary.Write(w, binary.LittleEndian, uint32(len(value))); err != nil {
		return err
	}

	if _, err := w.Write(keyBytes); err != nil {
		return err
	}

	if _, err := w.Write(valBytes); err != nil {
		return err
	}

	return nil
}

func ReadRecord(r io.Reader) (string, string, error) {
	var keyLen uint32
	var valLen uint32

	if err := binary.Read(r, binary.LittleEndian, &keyLen); err != nil {
		return "", "", err
	}

	if err := binary.Read(r, binary.LittleEndian, &valLen); err != nil {
		return "", "", err
	}

	key := make([]byte, keyLen)
	val := make([]byte, valLen)

	if _, err := io.ReadFull(r, key); err != nil {
		return "", "", err
	}

	if _, err := io.ReadFull(r, val); err != nil {
		return "", "", err
	}

	return string(key), string(val), nil

}
