package cron

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartS3Backup_EmptyBucketSkips(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "links.db")
	_ = os.WriteFile(dbPath, []byte("test"), 0644)
	stop, err := StartS3Backup("", "backups/", dbPath, "0 0 * * *")
	if err != nil {
		t.Fatal(err)
	}
	if stop == nil {
		t.Fatal("stop func nil")
	}
	stop()
}
