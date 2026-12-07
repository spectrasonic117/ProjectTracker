// Package desktop connects the Wails webview to native files and PostgreSQL.
package desktop

import (
	"context"
	"path/filepath"

	"github.com/spectrasonic117/ProjectTracker/internal/database"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type Service struct {
	Window *application.WebviewWindow
	db     database.Store
}

func (s *Service) Ping(ctx context.Context, connectionString string) error {
	return s.db.Ping(ctx, connectionString)
}

func (s *Service) Load(ctx context.Context, connectionString string) (*string, error) {
	return s.db.Load(ctx, connectionString)
}

func (s *Service) Save(ctx context.Context, connectionString, snapshot string) error {
	return s.db.Save(ctx, connectionString, snapshot)
}

func (s *Service) ExportBackup(snapshot, fileName string) error {
	path, err := application.Get().Dialog.SaveFile().AttachToWindow(s.Window).
		SetFilename(filepath.Base(fileName)).
		AddFilter("JSON", "*.json").PromptForSingleSelection()
	if err != nil || path == "" {
		return err
	}
	return writeBackup(path, snapshot)
}

func (s *Service) ImportBackup() (*string, error) {
	path, err := application.Get().Dialog.OpenFile().AttachToWindow(s.Window).
		SetTitle("Importar datos de ProjectTracker").
		AddFilter("JSON", "*.json").PromptForSingleSelection()
	if err != nil || path == "" {
		return nil, err
	}
	data, err := readBackup(path)
	if err != nil {
		return nil, err
	}
	return &data, nil
}
