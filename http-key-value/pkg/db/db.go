package db

import (
	"fmt"
	"io"
	"log"

	"github.com/anuchito/httpkeyvaluedb/pb"
	"github.com/golang/protobuf/proto"
)

type storage interface {
	Write(b []byte) (offset int64, err error)
	Read(offset int64) ([]byte, error)
}

// DB type
type DB struct {
	storage   storage
	offsetMap map[string]int64
	setter    *pbSetter
}

func (db *DB) pbAppend(entity *pb.Entity) (int64, error) {
	entityBytes, err := proto.Marshal(entity)
	if err != nil {
		return 0, fmt.Errorf("pb marshall error %v", err)
	}

	offset, err := db.storage.Write(entityBytes)
	if err != nil {
		return 0, err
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

	dataBuf, err := db.storage.Read(offset)
	if err != nil {
		return nil, err
	}

	entity, err := toPBEntity(dataBuf)
	if err != nil {
		return nil, err
	}

	if entity.Tombstone {
		return nil, nil
	}
	return entity, nil
}

// recover from a crash and populate in-memory hashmap from existing file
func (db *DB) recover() error {
	// start reading file at beginning
	offset := int64(0)

	// run through all key-value pairs and populate in-memory hashmap
	for i := 0; i < 8; i++ {
		dataBuf, err := db.storage.Read(offset)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		entity, err := toPBEntity(dataBuf)
		if err != nil {
			return err
		}

		db.offsetMap[entity.Key] = offset
		offset += int64(len(dataBuf)) + int64(8) // calculate next offset
	}
	return nil
}

func toPBEntity(bytes []byte) (*pb.Entity, error) {
	entity := &pb.Entity{}
	err := proto.Unmarshal(bytes, entity)

	if err != nil {
		return nil, fmt.Errorf("proto unmarshal error %v", err)
	}
	return entity, nil
}

// NewDB returns a new initialized DB
func NewDB(s storage) *DB {
	db := &DB{
		storage:   s,
		offsetMap: make(map[string]int64),
	}
	db.setter = newPBSetter(db.set)

	err := db.recover()
	if err != nil {
		log.Fatalf("error recovering from given filename: %v", err)
	}

	return db
}

type pbSetFunc func(*pb.Entity) error

type pbSetter struct {
	entityCh chan *pb.Entity
	errCh    chan error
}

func newPBSetter(setFunc pbSetFunc) *pbSetter {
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
