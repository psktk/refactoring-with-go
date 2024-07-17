package db

import (
	"log"

	"github.com/anuchito/httpkeyvaluedb/pb"
)

// Service provides all database methods
type Service struct {
	db        *Db
	queryChan chan *pb.Entity
	errChan   chan error
}

// NewService creates a new db-service based on the given db reference
func NewService(db *Db) *Service {
	s := &Service{
		db:        db,
		queryChan: make(chan *pb.Entity),
		errChan:   make(chan error),
	}

	err := db.Recover()
	if err != nil {
		log.Fatal("error recovering from given filename: " + err.Error())
	}

	go s.run()

	return s
}

// run starts single background thread for SET request in order to prevent
// concurrency issues during save.
func (s *Service) run() {
	for entity := range s.queryChan {
		s.errChan <- s.db.Set(entity)
	}
}

// Set and stores given entity
func (s *Service) Set(entity *pb.Entity) error {
	s.queryChan <- entity
	return <-s.errChan
}

// Get entity from database with given key
func (s *Service) Get(key string) (*pb.Entity, error) {
	return s.db.Get(key)
}

// Delete entity with given key from database
func (s *Service) Delete(key string) error {
	return s.db.Delete(key)
}
