package db

import "github.com/anuchito/httpkeyvaluedb/pb"

// Service provides all database methods
type Service struct {
	db                *Db
	SetRequestChannel chan *SetRequest
}

// SetRequest is input for the worker non-buffered channel. Response will be
// send to the resultChannel
type SetRequest struct {
	Entity        *pb.Entity
	ResultChannel chan error
}

// NewService creates a new db-service based on the given db reference
func NewService(db *Db) *Service {
	return &Service{db: db}
}

// Set and stores given entity
func (s *Service) Set(entity *pb.Entity) error {
	return s.db.Set(entity)
}

// Get entity from database with given key
func (s *Service) Get(key string) (*pb.Entity, error) {
	return s.db.Get(key)
}

// Delete entity with given key from database
func (s *Service) Delete(key string) error {
	return s.db.Delete(key)
}
