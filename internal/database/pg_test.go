package database_test

import (
	"context"
	"testing"

	"github.com/fgoncalvesaf/capitole-challenge/internal/database"
	"github.com/fgoncalvesaf/capitole-challenge/internal/mock"
)

func TestNew(t *testing.T) {
	dsn := mock.GetMockDB(t, context.Background(), "testdb", "postgres", "postgres")
	db, close := database.New(dsn)
	defer close()

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get sql.DB from gorm.DB: %v", err)
	}

	err = sqlDB.Ping()
	if err != nil {
		t.Fatalf("failed to ping sql.DB: %v", err)
	}
}
