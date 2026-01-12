package app

import (
	"log"
	"os"
	"path/filepath"

	"github.com/WowoEngine/SawitDB-Go/internal/config"
	"github.com/WowoEngine/SawitDB-Go/internal/engine"
	"github.com/WowoEngine/SawitDB-Go/internal/entity"
	"github.com/WowoEngine/SawitDB-Go/internal/event"
	"github.com/WowoEngine/SawitDB-Go/internal/utils"
)

func Bootstrap() (*engine.SawitDB, error) {
	if err := config.LoadEnv("config.cpo"); err != nil {
		log.Fatal(err)
	}

	cfg := config.NewConfig()

	bulog, _ := utils.NewBulog(cfg.LogPath())
	dbevent, _ := event.NewDBEventHandler(cfg.CdcFilePath(), bulog)
	dbPath := "example.sawit"
	if _, err := os.Stat(dbPath); err == nil {
		os.Remove(dbPath)
	}

	absPath, _ := filepath.Abs(dbPath)

	db, err := engine.NewSawitDB(absPath, dbevent, &entity.EngineOption{
		IsEvent: cfg.CdcAdapter() != "",
	})
	if err != nil {
		log.Fatalf("Failed to create DB: %v", err)
	}

	return db, nil
}
