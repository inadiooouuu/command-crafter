package storage

import (
	"errors"
	"testing"

	"github.com/inadiooouuu/command-crafter/internal/domain"
)

func TestSQLiteStorageCRUD(t *testing.T) {
	store, err := NewSQLiteStorageAt(t.TempDir())
	if err != nil {
		t.Fatalf("NewSQLiteStorageAt failed: %v", err)
	}
	defer store.Close()

	cmd := domain.Command{
		Name:        "greet",
		Description: "Say hi",
		Type:        domain.ShellCommand,
		Steps:       []string{"echo hi"},
	}

	if err := store.Save(cmd); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	got, err := store.Load("greet")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got.Name != cmd.Name || got.Description != cmd.Description || got.Type != cmd.Type || len(got.Steps) != 1 || got.Steps[0] != "echo hi" {
		t.Fatalf("Load mismatch: got %+v, want %+v", got, cmd)
	}

	list, err := store.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("List len = %d, want 1", len(list))
	}

	if err := store.Delete("greet"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if _, err := store.Load("greet"); !errors.Is(err, domain.ErrCommandNotFound) {
		t.Fatalf("Load after Delete = %v, want ErrCommandNotFound", err)
	}

	if err := store.Delete("greet"); !errors.Is(err, domain.ErrCommandNotFound) {
		t.Fatalf("Delete missing = %v, want ErrCommandNotFound", err)
	}
}
