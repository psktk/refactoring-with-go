package db

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/anuchito/httpkeyvaluedb/pb"
	"github.com/golang/protobuf/proto"
)

// DB type
type DB struct {
	file      storage
	offsetMap map[string]int64
	setter    *pbSetter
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

func (db *DB) pbAppend(entity *pb.Entity) (int64, error) {
	entityBytes, err := proto.Marshal(entity)
	if err != nil {
		return 0, fmt.Errorf("pb marshall error %v", err)
	}
	byteBuffer := writeBinaryBufferLength(entityBytes)
	offset, err := db.file.Seek(0, 2)
	if err != nil {
		return 0, fmt.Errorf("file seek error %v", err)
	}
	_, err = byteBuffer.Write(entityBytes)
	if err != nil {
		return 0, fmt.Errorf("error writing byte buffer %v", err)
	}
	_, err = db.file.Write(byteBuffer.Bytes())
	if err != nil {
		return 0, fmt.Errorf("entity data file write error %v", err)
	}
	return offset, nil
}

func (db *DB) Set(entity *pb.Entity) error {
	return db.setter.Set(entity)
}

// Set / stores a key-value pair in the database
func (db *DB) set(entity *pb.Entity) error {
	offset, err := db.pbAppend(entity)
	if err != nil {
		return err
	}
	db.offsetMap[entity.Key] = offset
	return nil
}

// Delete an entry for given key from database
func (db *DB) Delete(key string) error {
	entity := &pb.Entity{Tombstone: true, Key: key}
	offset, err := db.pbAppend(entity)
	if err != nil {
		return err
	}
	db.offsetMap[key] = offset
	return nil
}

// Get a key-value pair from the database
func (db *DB) Get(key string) (*pb.Entity, error) {
	offset, ok := db.offsetMap[key]
	if !ok {
		return nil, nil
	}
	_, err := db.file.Seek(offset, 0)
	if err != nil {
		return nil, fmt.Errorf("file seek error %v", err)
	}
	size, err := db.readSize()
	if err != nil {
		return nil, fmt.Errorf("read size error, %v", err)
	}
	entity, err := db.readPbData(size)
	if err != nil {
		return nil, fmt.Errorf("key readData error, %v", err)
	}
	if entity.Tombstone {
		return nil, nil
	}
	return entity, nil
}

func (db *DB) readSize() (uint64, error) {
	intsize := 8
	byteBuffer := make([]byte, intsize)
	_, err := db.file.Read(byteBuffer)
	if err != nil {
		return 0, err
	}
	var b = bytes.NewReader(byteBuffer)
	var readSize uint64
	err = binary.Read(b, binary.LittleEndian, &readSize)
	if err != nil {
		return 0, err
	}
	return readSize, nil
}

// Recover from a crash and populate in-memory hashmap from existing file
func (db *DB) Recover() error {
	// start reading file at beginning
	offset := int64(0)
	_, err := db.file.Seek(offset, 0)
	if err != nil {
		return fmt.Errorf("file seek error %v", err)
	}
	// run through all key-value pairs and populate in-memory hashmap
	for i := 0; i < 8; i++ {
		size, err := db.readSize()
		if err != nil && err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read size error, %v", err)
		}
		entity, err := db.readPbData(size)
		if err != nil && err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("key readData error, %v", err)
		}
		db.offsetMap[entity.Key] = offset
		offset += int64(size) + int64(8) // calculate next offset
	}
	return nil
}

func (db *DB) readPbData(lengthOf uint64) (*pb.Entity, error) {
	dataBuf := make([]byte, lengthOf)
	_, err := db.file.Read(dataBuf)
	if err != nil {
		return nil, err
	}

	entity := &pb.Entity{}
	err = proto.Unmarshal(dataBuf, entity)

	if err != nil {
		return nil, fmt.Errorf("proto unmarshal error %v", err)
	}
	return entity, nil
}

// NewDB returns a new initialized DB
func NewDB(filename string) *DB {
	db := &DB{
		file:      NewFile(filename),
		offsetMap: make(map[string]int64),
	}
	db.setter = NewPBSetter(db.set)

	err := db.Recover()
	if err != nil {
		log.Fatalf("error recovering from given filename: %v", err)
	}

	return db
}

func openFile(name string) *os.File {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		log.Fatalf("error file opening: %v", err)
	}
	return file
}

type pbSetFunc func(*pb.Entity) error

type pbSetter struct {
	entityCh chan *pb.Entity
	errCh    chan error
}

func NewPBSetter(setFunc pbSetFunc) *pbSetter {
	s := &pbSetter{
		entityCh: make(chan *pb.Entity),
		errCh:    make(chan error),
	}

	// start single background thread for SET request in order to prevent
	// concurrency issues during save.
	go func() {
		for entity := range s.entityCh {
			s.errCh <- setFunc(entity)
		}
	}()

	return s
}

func (s *pbSetter) Set(entity *pb.Entity) error {
	s.entityCh <- entity
	return <-s.errCh
}

type storage interface {
	Seek(offset int64, whence int) (int64, error)
	Write(b []byte) (int, error)
	Read(b []byte) (int, error)
}

type file struct {
	*os.File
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
