package main

import (
	"context"

	"github.com/itsviktor/sir/internal/config"
	"github.com/itsviktor/sir/internal/domain"
	"github.com/itsviktor/sir/internal/inspector"
	"github.com/itsviktor/sir/internal/sqlite"
	"github.com/itsviktor/sir/internal/utils"
)

func main() {
	cfg := config.Load()

	var i inspector.Inspector
	switch cfg.Driver {
	case config.DriverSqlite:
		i = sqlite.NewInspector()
	}

	tables, err := i.Inspect(context.Background(), "test.db")
	if err != nil {
		utils.Fatal("failed to inspect database", "description", err.Error())
	}

	domains, err := domain.LoadUserQueries("queries")
	if err != nil {
		utils.Fatal("failed to loading user queries", "description", err.Error())
	}
	_ = domains
	_ = tables
}
