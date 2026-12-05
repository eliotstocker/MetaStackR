package db

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestRepository_DB_Error_Paths(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	repo := NewRepository(&DB{DB: sqlDB})
	ctx := context.Background()

	// 1. GetChildPRByRepoAndNumber database error
	mock.ExpectQuery("SELECT (.+) FROM child_prs").
		WillReturnError(fmt.Errorf("db connection failed"))

	_, err = repo.GetChildPRByRepoAndNumber(ctx, "owner/repo", 1)
	if err == nil {
		t.Errorf("GetChildPRByRepoAndNumber expected db error, got nil")
	}

	// 2. GetCachedInstallationToken database error
	mock.ExpectQuery("SELECT token FROM app_installation_tokens").
		WillReturnError(fmt.Errorf("db connection failed"))

	_, err = repo.GetCachedInstallationToken(ctx, 123)
	if err == nil {
		t.Errorf("GetCachedInstallationToken expected db error, got nil")
	}

	// 3. SaveInstallationToken database error
	mock.ExpectExec("INSERT INTO app_installation_tokens").
		WillReturnError(fmt.Errorf("db exec failed"))

	err = repo.SaveInstallationToken(ctx, 123, "token", time.Now())
	if err == nil {
		t.Errorf("SaveInstallationToken expected db error, got nil")
	}

	// 4. CreateMergeAuditLog database error
	mock.ExpectExec("INSERT INTO merge_audit_logs").
		WillReturnError(fmt.Errorf("db exec failed"))

	err = repo.CreateMergeAuditLog(ctx, uuid.New(), "MERGE", map[string]string{"status": "SUCCESS"})
	if err == nil {
		t.Errorf("CreateMergeAuditLog expected db error, got nil")
	}
}
