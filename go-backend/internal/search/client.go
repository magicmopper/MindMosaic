package search

import (
	"fmt"
	"sync"

	"github.com/magicmopper/mindmosaic/internal/config"
	"github.com/magicmopper/mindmosaic/pkg/logger"
	"github.com/meilisearch/meilisearch-go"
)

var (
	Client  meilisearch.ServiceManager
	once    sync.Once
	initErr error
)

func InitSearch() error {
	once.Do(func() {
		cfg, err := config.GetConfig()
		if err != nil {
			initErr = err
			return
		}

		if cfg.SearchEnabled != "true" {
			logger.Info("disable meilisearch")
			return
		}

		hostURL := fmt.Sprintf("https://%s:%s", cfg.SearchHost, cfg.SearchPort)
		Client := meilisearch.New(hostURL, meilisearch.WithAPIKey(cfg.SearchAPIKey))

		_, err = Client.Health()
		if err != nil {
			initErr = fmt.Errorf("connect meilisearch failed: %w", err)
			return
		}

		logger.Info("init meilisearch client success")
	})
	return initErr
}
