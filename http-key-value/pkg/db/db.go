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
	file      *os.File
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

func (db *DB) writeFile(data []byte) error {
	byteBuffer := writeBinaryBufferLength(data)
	_, err := byteBuffer.Write(data)
	if err != nil {
		return fmt.Errorf("error writing byte buffer %v", err)
	}

	_, err = db.file.Write(byteBuffer.Bytes())
	if err != nil {
		return fmt.Errorf("entity size file write error %v", err)
	}

	return nil
}

func (db *DB) pbAppend(entity *pb.Entity) (int64, error) {
	entityBytes, err := proto.Marshal(entity)
	if err != nil {
		return 0, fmt.Errorf("pb marshall error %v", err)
	}

	offset, err := db.file.Seek(0, 2)
	if err != nil {
		return 0, fmt.Errorf("file seek error %v", err)
	}

	err = db.writeFile(entityBytes)
	if err != nil {
		return 0, err
	}

	return offset, nil
}

// Set / stores a key-value pair in the database
func (db *DB) Set(entity *pb.Entity) error {
	return db.setter.Do(entity, db.set)
}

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

	entity, _, err := readFileToPbEntity(db.file)
	if err != nil {
		return nil, err
	}

	if entity.Tombstone {
		return nil, nil
	}
	return entity, nil
}

func readFileToPbEntity(file *os.File) (*pb.Entity, uint64, error) {
	size, err := readSize(file)
	if err == io.EOF {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, fmt.Errorf("read size error, %v", err)
	}
	entity, err := readPbData(file, size)
	if err == io.EOF {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, fmt.Errorf("key readData error, %v", err)
	}
	return entity, size, nil
}

func readSize(file *os.File) (uint64, error) {
	byteBuffer := make([]byte, 8)
	_, err := file.Read(byteBuffer)
	if err != nil {
		return 0, err
	}

	var size uint64
	err = binary.Read(bytes.NewReader(byteBuffer), binary.LittleEndian, &size)
	return size, err
}

// Recover from a crash and populate in-memory hashmap from existing file
func (db *DB) Recover() error {
	// start reading file at beginning
	_, err := db.file.Seek(0, 0)
	if err != nil {
		return fmt.Errorf("file seek error %v", err)
	}

	return db.readFileToMap()
}

// run through all key-value pairs and populate in-memory hashmap
func (db *DB) readFileToMap() error {
	offset := int64(0)
	for i := 0; i < 8; i++ {
		entity, size, err := readFileToPbEntity(db.file)
		if err != nil {
			return err
		}
		if entity == nil {
			break
		}

		db.offsetMap[entity.Key] = offset
		offset += int64(size) + int64(8) // calculate next offset
	}
	return nil
}

func readPbData(file *os.File, lengthOf uint64) (*pb.Entity, error) {
	dataBuf := make([]byte, lengthOf)
	_, err := file.Read(dataBuf)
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

func openFile(name string) *os.File {
	f, err := os.OpenFile(name, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		log.Fatalf("error file opening: %v", err)
	}
	return f
}

// NewDB return a new initialized DB
func NewDB(filename string) *DB {
	db := &DB{
		file:      openFile(filename),
		offsetMap: make(map[string]int64),
		setter:    newSetter(),
	}

	err := db.Recover()
	if err != nil {
		log.Fatal("error recovering from given filename: " + err.Error())
	}

	return db
}

type pbSetter struct {
	queryChan chan *pb.Entity
	errChan   chan error
	setFunc   func(*pb.Entity) error
}

// newSetter starts a single background thread for SET requests in order to prevent
// concurrency issues during save and returns a setter object.
func newSetter() *pbSetter {
	s := &pbSetter{
		queryChan: make(chan *pb.Entity),
		errChan:   make(chan error),
	}

	go func() {
		for entity := range s.queryChan {
			s.errChan <- s.setFunc(entity)
		}
	}()

	return s
}

func (s *pbSetter) Do(entity *pb.Entity, setFunc func(*pb.Entity) error) error {
	s.setFunc = setFunc
	s.queryChan <- entity
	return <-s.errChan
}
