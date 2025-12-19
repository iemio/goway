package storage

import (
	"goway/internal/logger"
)

// sentinel error:

type LocalStore struct {
	*logger.Logger
	Path  string
	store map[string][]byte
}

func NewLocalStore(path string) *LocalStore {

	return &LocalStore{
		Logger: logger.NewLogger("LOCAL"),
		Path:   path,
	}
}

func (l *LocalStore) Save(key string, val []byte) error {
	l.Log("Saving " + key + " to " + l.Path)

	return nil
}

func (l *LocalStore) Load(key string) ([]byte, error) {
	l.Log("Loading " + key + " from " + l.Path)
	data, ok := l.store[key]
	if !ok {
		return nil, ErrNotFound
	}
	return data, nil
}
