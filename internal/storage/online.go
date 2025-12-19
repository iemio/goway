package storage

import (
	gohttplib "goway/internal/client"
	"goway/internal/logger"
)

type OnlineStore struct {
	*logger.Logger
	*gohttplib.Client
	URL string
}

func NewOnlineStore(url string, httpOpts ...gohttplib.Option) *OnlineStore {
	return &OnlineStore{
		Logger: logger.NewLogger("ONLINE"),
		Client: gohttplib.NewClient(url, httpOpts...),
	}
}

func (o *OnlineStore) Save(key string, data []byte) error {
	o.Log("Uploading " + key + " to " + o.URL)

	return nil
}

func (o *OnlineStore) Load(key string) ([]byte, error) {
	o.Log("Downloading " + key + " from " + o.URL)

	return []byte("…"), nil
}
