package mobile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"com.github.yzh44yzh/canon_d/internal/history"
	"fyne.io/fyne/v2"
)

// StorageApp is the Fyne application capability needed to locate app-private files.
type StorageApp interface {
	Storage() fyne.Storage
}

const statisticsDirectory = "statistics"

// OpenHistory opens the app's independent history in its own private directory.
func OpenHistory(application StorageApp) (*history.Store, error) {
	root := application.Storage().RootURI()
	if root.Scheme() != "file" {
		return nil, fmt.Errorf("statistics root is not a file URI: %s", root.String())
	}

	rootPath := root.Path()
	if rootPath == "" || !filepath.IsAbs(rootPath) {
		return nil, errors.New("statistics root has no absolute path")
	}

	directory := filepath.Join(rootPath, statisticsDirectory)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, fmt.Errorf("create statistics directory: %w", err)
	}

	store, err := history.Open(directory)
	if err != nil {
		return nil, fmt.Errorf("open mobile statistics: %w", err)
	}

	return store, nil
}
