package db

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestDB_RunMigrations(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &DB{DB: sqlDB}
	ctx := context.Background()

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("ALTER TABLE tracked_meta_repos ADD COLUMN IF NOT EXISTS submodule_changes_only").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("ALTER TABLE tracked_meta_repos ADD COLUMN IF NOT EXISTS vcs_provider").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("ALTER TABLE tracked_meta_repos ADD COLUMN IF NOT EXISTS gitlab_project_id").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("ALTER TABLE tracked_meta_repos ADD COLUMN IF NOT EXISTS vcs_token").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = d.RunMigrations(ctx)
	if err != nil {
		t.Errorf("RunMigrations failed: %v", err)
	}
}

func TestDB_Connect_InvalidPort(t *testing.T) {
	ctx := context.Background()
	_, err := Connect(ctx, "postgres://invalid:invalid@localhost:99999/nonexistent?sslmode=disable")
	if err == nil {
		t.Errorf("Expected error connecting to invalid DB connection string")
	}
}
