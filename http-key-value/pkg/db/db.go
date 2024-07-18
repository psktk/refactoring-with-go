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
	filename  string
	fileWrite *os.File
	fileRead  *os.File
	offsetMap map[string]int64
	queryChan chan *pb.Entity
	errChan   chan error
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

func writeBuffer(data []byte) (*bytes.Buffer, error) {
	buf := writeBinaryBufferLength(data)
	_, err := buf.Write(data) // err is always nil
	return buf, err
}

func seekAndWrite(file *os.File, data []byte) (int64, error) {
	offset, err := file.Seek(0, 2)
	if err != nil {
		return 0, fmt.Errorf("file seek error %v", err)
	}

	buffer, err := writeBuffer(data)
	if err != nil {
		return 0, fmt.Errorf("error writing byte buffer %v", err)
	}

	_, err = file.Write(buffer.Bytes())
	if err != nil {
		return 0, fmt.Errorf("entity size file write error %v", err)
	}

	return offset, nil
}

func (db *DB) pbAppend(entity *pb.Entity) (int64, error) {
	entityBytes, err := proto.Marshal(entity)
	if err != nil {
		return 0, fmt.Errorf("pb marshall error %v", err)
	}
	return seekAndWrite(db.fileWrite, entityBytes)
}

// Set / stores a key-value pair in the database
func (db *DB) Set(entity *pb.Entity) error {
	db.queryChan <- entity
	return <-db.errChan
}

// set sets entity received from queryChan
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
	return seekAndRead(db.fileRead, offset)
}

func seekAndRead(file *os.File, offset int64) (*pb.Entity, error) {
	_, err := file.Seek(offset, 0)
	if err != nil {
		return nil, fmt.Errorf("file seek error %v", err)
	}

	entity, _, err := readFileToPbEntity(file)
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

	var readSize uint64
	err = binary.Read(bytes.NewReader(byteBuffer), binary.LittleEndian, &readSize)
	if err != nil {
		return 0, err
	}
	return readSize, nil
}

// Recover from a crash and populate in-memory hashmap from existing file
func (db *DB) Recover() error {
	// start reading file at beginning
	offset := int64(0)
	_, err := db.fileRead.Seek(offset, 0)
	if err != nil {
		return fmt.Errorf("file seek error %v", err)
	}

	return db.readFileToMap()
}

// run through all key-value pairs and populate in-memory hashmap
func (db *DB) readFileToMap() error {
	offset := int64(0)
	for i := 0; i < 8; i++ {
		entity, size, err := readFileToPbEntity(db.fileRead)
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

func openFileWrite(filename string) *os.File {
	fileWrite, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("error file opening for write")
	}
	return fileWrite
}

func openFileRead(filename string) *os.File {
	fileRead, err := os.OpenFile(filename, os.O_RDONLY, 0644)
	if err != nil {
		log.Fatalf("error file opening for read")
	}
	return fileRead
}

// NewDB return a new initialized DB
func NewDB(filename string) *DB {
	db := &DB{
		filename:  filename,
		fileWrite: openFileWrite(filename),
		fileRead:  openFileRead(filename),
		offsetMap: make(map[string]int64),
		queryChan: make(chan *pb.Entity),
		errChan:   make(chan error),
	}

	err := db.Recover()
	if err != nil {
		log.Fatal("error recovering from given filename: " + err.Error())
	}

	go db.run()

	return db
}

// run starts single background thread for SET request in order to prevent
// concurrency issues during save.
func (db *DB) run() {
	for entity := range db.queryChan {
		db.errChan <- db.set(entity)
	}
}
