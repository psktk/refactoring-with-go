package db

import (
	"log"
	"os"
)

type storage interface {
	Seek(offset int64, whence int) (int64, error)
	Write(b []byte) (int, error)
	Read(b []byte) (int, error)
}

type file struct {
	*os.File
}

func openFile(name string) *os.File {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		log.Fatalf("error file opening: %v", err)
	}
	return file
}

func NewFile(name string) *file {
	return &file{File: openFile(name)}
}

func (f *file) Seek(offset int64, whence int) (int64, error) {
	offset, err := f.File.Seek(offset, whence)
	if err != nil {
		return 0, err
	}
	return offset, nil
}

func (f *file) Write(b []byte) (int, error) {
	n, err := f.File.Write(b)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func (f *file) Read(b []byte) (int, error) {
	n, err := f.File.Read(b)
	if err != nil {
		return 0, err
	}
	return n, nil
}
