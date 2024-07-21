package db

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"os"
)

type storage interface {
	Seek(offset int64, whence int) (int64, error)
	Write(b []byte) (int, error)
	ReadSize() (uint64, error)
	Read(b []byte) (int, error)
}

type file struct {
	file *os.File
}

func openFile(name string) *os.File {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		log.Fatalf("error file opening: %v", err)
	}
	return file
}

func NewFile(name string) *file {
	return &file{file: openFile(name)}
}

func (f *file) Seek(offset int64, whence int) (int64, error) {
	offset, err := f.file.Seek(offset, whence)
	if err != nil {
		return 0, err
	}
	return offset, nil
}

func writeBinaryBufferLength(data []byte) *bytes.Buffer {
	var length = uint64(len(data))
	buf := new(bytes.Buffer)
	err := binary.Write(buf, binary.LittleEndian, length)
	if err != nil {
		log.Fatalf("error writing data length %v", err)
	}
	return buf
}

func (f *file) Write(b []byte) (int, error) {
	byteBuffer := writeBinaryBufferLength(b)
	_, err := byteBuffer.Write(b)
	if err != nil {
		return 0, fmt.Errorf("error writing byte buffer %v", err)
	}

	n, err := f.file.Write(byteBuffer.Bytes())
	if err != nil {
		return 0, fmt.Errorf("entity data file write error %v", err)
	}

	return n, nil
}

func (f *file) ReadSize() (uint64, error) {
	byteBuffer := make([]byte, 8)
	_, err := f.file.Read(byteBuffer)
	if err != nil {
		return 0, err
	}
	var b = bytes.NewReader(byteBuffer)
	var size uint64
	err = binary.Read(b, binary.LittleEndian, &size)
	if err != nil {
		return 0, err
	}
	return size, nil
}

func (f *file) Read(b []byte) (int, error) {
	n, err := f.file.Read(b)
	if err != nil {
		return 0, err
	}
	return n, nil
}
