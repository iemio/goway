package storage

import (
	"errors"
	"fmt"
	"goway/internal/logger"
)

type StorageService struct {
	local  Storage
	online Storage
	log    *logger.Logger
}

func NewStorageService(
	local, online Storage,
	log *logger.Logger,
) *StorageService {
	return &StorageService{local, online, log}
}

func (svc *StorageService) Get(key string) ([]byte, error) {
	data, err := svc.local.Load(key)

	if err != nil && !errors.Is(err, ErrNotFound) {
		// unexpected error in cachem, bubble up
		return nil, fmt.Errorf("cache error: %w", err)
	}

	if err != nil && errors.Is(err, ErrNotFound) {
		svc.log.Log(fmt.Sprintf("cache miss: %s", key))
	} else {
		return data, nil
	}

	// 2) Fallback to online
	data, err = svc.online.Load(key)
	if err != nil {
		// real failure: wrap and bubble up
		return nil, fmt.Errorf("online fetch failed: %w", err)
	}

	// 3) Populate cache (best-effort)
	if err := svc.local.Save(key, data); err != nil {
		svc.log.Log(fmt.Sprintf("warning: failed to populate cache: %v", err))
	}

	if len(data) == 0 {
		// key truly missing upstream
		return nil, ErrNotFound
	}
	return data, nil
}

type Service struct {
	store Storage
}

func NewService(s Storage) *Service {
	return &Service{store: s}
}

func (svc *Service) Get(key string) ([]byte, error) {
	return svc.store.Load(key)
}
