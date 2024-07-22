package db

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"strconv"
	"sync"
	"testing"

	"github.com/anuchito/httpkeyvaluedb/pb"
)

var testdb = "db.test.bin"

func clean(filename string) error {
	err := os.Remove(filename)

	if err != nil {
		return err
	}
	return nil
}

func before(filename string) {
	err := clean(filename)
	if err != nil {
		log.Print("setup: could not delete db file: ", err)
	}
}

func teardown(filename string) {
	err := clean(filename)
	if err != nil {
		log.Fatal("teardown: could not delete db file: ", err)
	}
}

func TestSingleGet(t *testing.T) {
	before(testdb)
	defer teardown(testdb)
	db := NewDB(NewFile(testdb))
	key := "foo-key"
	value := "foo-value"
	entity := &pb.Entity{Tombstone: false, Key: key, Value: []byte(value)}
	err := db.Set(entity)
	if err != nil {
		t.Fatalf("error append")
	}
	readEntity, err := db.Get(key)
	if err != nil {
		t.Fatalf("error getting entity %v", err)
	}
	if !reflect.DeepEqual(entity, readEntity) {
		t.Fatalf("expected %v, got %v", entity, readEntity)
	}
}

func TestMultipleGet(t *testing.T) {
	before(testdb)
	defer teardown(testdb)
	db := NewDB(NewFile(testdb))
	key := "foo-key"
	value := "foo-value"
	entity := &pb.Entity{Tombstone: false, Key: key, Value: []byte(value)}
	err := db.Set(entity)
	if err != nil {
		t.Fatalf("error setting entity 1")
	}
	key1 := "foo-key-1"
	value1 := "foo-value-1"
	entity1 := &pb.Entity{Tombstone: false, Key: key1, Value: []byte(value1)}
	err = db.Set(entity1)
	if err != nil {
		t.Fatalf("error setting entity 2")
	}
	readEntity, err := db.Get(key)
	if err != nil {
		t.Fatalf("error getting entity %v", err)
	}
	readEntity1, err := db.Get(key1)
	if err != nil {
		t.Fatalf("error getting entity %v", err)
	}
	if !reflect.DeepEqual(entity, readEntity) {
		t.Fatalf("expected %v, got %v", entity, readEntity)
	}
	if !reflect.DeepEqual(entity1, readEntity1) {
		t.Fatalf("expected %v, got %v", entity1, readEntity1)
	}
}

func TestSingleDelete(t *testing.T) {
	// prepare
	before(testdb)
	defer teardown(testdb)
	db := NewDB(NewFile(testdb))
	key := "foo-key"
	value := "foo-value"
	entity := &pb.Entity{Tombstone: false, Key: key, Value: []byte(value)}
	err := db.Set(entity)
	if err != nil {
		t.Fatalf("error append")
	}
	err = db.Delete(key)
	if err != nil {
		t.Fatalf("error deleting entity %v", err)
	}
	readEntity, err := db.Get(key)
	if readEntity != nil || err != nil {
		t.Fatalf("readEntity expected nil, got %v", readEntity)
	}
}

func TestSingleRecover(t *testing.T) {
	// prepare
	before(testdb)
	defer teardown(testdb)
	db := NewDB(NewFile(testdb))
	key := "foo-key"
	value := "foo-value"
	entity := &pb.Entity{Tombstone: false, Key: key, Value: []byte(value)}
	err := db.Set(entity)
	if err != nil {
		t.Fatalf("error append")
	}

	// clear map
	db.offsetMap = make(map[string]int64)

	err = db.Recover()
	if err != nil {
		t.Fatalf("error recovering %v", err)
	}

	readEntity, err := db.Get(key)
	if err != nil {
		t.Fatalf("error deleting entity %v", err)
	}
	if !reflect.DeepEqual(entity, readEntity) {
		t.Fatalf("error entities not equal after recovering")
	}

}

func TestSingleRecoverWithDelete(t *testing.T) {
	// prepare
	before(testdb)
	defer teardown(testdb)
	db := NewDB(NewFile(testdb))
	key := "foo-key"
	value := "foo-value"
	entity := &pb.Entity{Tombstone: false, Key: key, Value: []byte(value)}
	err := db.Set(entity)
	if err != nil {
		t.Fatalf("error SET")
	}

	err = db.Delete(key)
	if err != nil {
		t.Fatalf("error DELETE")
	}

	// clear map
	db.offsetMap = make(map[string]int64)

	err = db.Recover()
	if err != nil {
		t.Fatalf("error recovering %v", err)
	}

	readEntity, err := db.Get(key)
	if readEntity != nil || err != nil {
		t.Fatalf("readEntity expected nil, got %v", readEntity)
	}
}

func TestMultipleRecover(t *testing.T) {
	before(testdb)
	defer teardown(testdb)
	db := NewDB(NewFile(testdb))

	// first item
	key := "foo-key"
	value := "foo-value"
	entity := &pb.Entity{Tombstone: false, Key: key, Value: []byte(value)}
	err := db.Set(entity)
	if err != nil {
		t.Fatalf("error setting entity 1")
	}

	// second item
	key1 := "foo-key-1"
	value1 := "foo-value-1"
	entity1 := &pb.Entity{Tombstone: false, Key: key1, Value: []byte(value1)}
	err = db.Set(entity1)
	if err != nil {
		t.Fatalf("error setting entity 2")
	}

	// third item
	key2 := "foo-key-2"
	value2 := "foo-value-2"
	entity2 := &pb.Entity{Tombstone: false, Key: key2, Value: []byte(value2)}
	err = db.Set(entity2)
	if err != nil {
		t.Fatalf("error setting entity 3")
	}

	// act
	// clear map
	db.offsetMap = make(map[string]int64)
	err = db.Recover()
	if err != nil {
		t.Fatalf("error recovering %v", err)
	}
	readEntity, err := db.Get(key)
	if err != nil {
		t.Fatalf("error getting entity %v", err)
	}
	readEntity1, err := db.Get(key1)
	if err != nil {
		t.Fatalf("error getting entity1 %v", err)
	}
	readEntity2, err := db.Get(key2)
	if err != nil {
		t.Fatalf("error getting entity2 %v", err)
	}

	// assert
	if !reflect.DeepEqual(entity, readEntity) {
		t.Fatalf("expected %v, got %v", entity, readEntity)
	}
	if !reflect.DeepEqual(entity1, readEntity1) {
		t.Fatalf("expected %v, got %v", entity1, readEntity1)
	}
	if !reflect.DeepEqual(entity2, readEntity2) {
		t.Fatalf("expected %v, got %v", entity2, readEntity2)
	}
}

func TestMultipleSet(t *testing.T) {
	// prepare testint
	before(testdb)
	defer teardown(testdb)
	db := NewDB(NewFile(testdb))

	var wg sync.WaitGroup
	maxItems := 1000
	buffChan := make(chan int, maxItems)
	for i := 0; i < maxItems; i++ {
		buffChan <- i
	}
	close(buffChan)

	maxConcurrency := 4
	for i := 0; i < maxConcurrency; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			for j := range buffChan {
				// set foo-key-i and foo-value-i as entry in db
				key := "foo-key-" + strconv.Itoa(j)
				value := "foo-value-" + strconv.Itoa(j)
				err := db.Set(&pb.Entity{Key: key, Value: []byte(value)})
				if err != nil {
					fmt.Printf("error inserting key-value: [T%d] %d\n", index, j)
				}
			}
		}(i)
	}

	wg.Wait() // wait for all goroutines to finish

	// check if all key-values are inserted correctly
	mapLen := len(db.offsetMap)
	if maxItems != mapLen {
		t.Fatalf("mapLen: expected %d, got %d", maxItems, mapLen)
	}

	for i := 0; i < maxItems; i++ {
		expectedKey := "foo-key-" + strconv.Itoa(i)
		expectedValue := "foo-value-" + strconv.Itoa(i)
		entity, err := db.Get(expectedKey)
		if err != nil {
			fmt.Printf("error getting key-value: %d\n", i)
		}
		if string(expectedValue) != string(entity.Value) {
			t.Fatalf("value expected %v, got %v", expectedValue, entity.Value)
		}
	}
}
