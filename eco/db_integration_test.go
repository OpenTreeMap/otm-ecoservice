package eco

import (
	"os"
	"strings"
	"testing"
)

func TestOpenDatabaseConnectionIntegration(t *testing.T) {
	if os.Getenv("OTM_PG_INTEGRATION") != "1" {
		t.Skip("set OTM_PG_INTEGRATION=1 to run PostgreSQL integration checks")
	}

	info := &DBInfo{
		User:     envOrDefault("OTM_DB_USER", "otm"),
		Password: envOrDefault("OTM_DB_PASSWORD", "otm"),
		Database: envOrDefault("OTM_DB_NAME", "otm"),
		Host:     envOrDefault("OTM_DB_HOST", "127.0.0.1"),
		Port:     envOrDefault("OTM_DB_PORT", "5432"),
		SSLMode:  envOrDefault("OTM_DB_SSLMODE", "disable"),
	}

	db, err := OpenDatabaseConnection(info)
	if err != nil {
		t.Fatalf("open database connection: %v", err)
	}
	defer db.Close()

	ctx := NewDBContext(db)
	defer ctx.Close()

	var value int
	if err := ctx.db.QueryRow("SELECT 1").Scan(&value); err != nil {
		t.Fatalf("run smoke query: %v", err)
	}

	if value != 1 {
		t.Fatalf("unexpected smoke query result: got %d, want 1", value)
	}

	var versionNum string
	if err := ctx.db.QueryRow("SHOW server_version_num").Scan(&versionNum); err != nil {
		t.Fatalf("read server version: %v", err)
	}

	if !strings.HasPrefix(versionNum, "18") {
		t.Fatalf("unexpected PostgreSQL version: got %q, want PostgreSQL 18", versionNum)
	}
}

func envOrDefault(name string, defaultValue string) string {
	value := os.Getenv(name)
	if value == "" {
		return defaultValue
	}

	return value
}