package storage

import "errors"

// sentinel error:
var ErrNotFound = errors.New("service: key not found anywhere")

type Storage interface {
	Save(key string, data []byte) error
	Load(key string) ([]byte, error)
}
