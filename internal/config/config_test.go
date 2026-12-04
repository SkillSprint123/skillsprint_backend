package config

import (
	"os"
	"strings"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	for _, tc := range []struct {
		name        string
		file        string
		envURL      string
		wantURL     string
		partitioned bool
		wantError   string
	}{
		{
			name:    "loads local file",
			file:    "DATABASE_URL='postgres://local/test'\nHTTP_ADDR=127.0.0.1:9090\n",
			wantURL: "postgres://local/test",
		},
		{
			name:    "environment takes precedence",
			file:    "DATABASE_URL=postgres://local/test\n",
			envURL:  "postgres://environment/test",
			wantURL: "postgres://environment/test",
		},
		{
			name:    "file is optional",
			envURL:  "postgres://environment/test",
			wantURL: "postgres://environment/test",
		},
		{
			name:        "partitioned browser sessions",
			file:        "BROWSER_SESSION_PARTITIONED=true\n",
			envURL:      "postgres://environment/test",
			wantURL:     "postgres://environment/test",
			partitioned: true,
		},
		{
			name:      "invalid browser session mode",
			file:      "BROWSER_SESSION_PARTITIONED=yes\n",
			envURL:    "postgres://environment/test",
			wantError: "invalid BROWSER_SESSION_PARTITIONED",
		},
		{
			name:      "missing configuration",
			wantError: "DATABASE_URL is required",
		},
		{
			name:      "malformed file hides credentials",
			file:      "DATABASE_URL=\"private-password\n",
			wantError: "cannot load .env; check file permissions and syntax",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			for _, key := range []string{"DATABASE_URL", "HTTP_ADDR", "DEV_USER_ID", "INTERVIEW_MODE", "BROWSER_SESSION_PARTITIONED"} {
				t.Setenv(key, "")
				if err := os.Unsetenv(key); err != nil {
					t.Fatal(err)
				}
			}
			if tc.file != "" {
				if err := os.WriteFile(".env", []byte(tc.file), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.envURL != "" {
				t.Setenv("DATABASE_URL", tc.envURL)
			}
			cfg, err := Load()
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("expected error %q, got %v", tc.wantError, err)
				}
				if strings.Contains(err.Error(), "private-password") {
					t.Fatal("error exposes credentials")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.DatabaseURL != tc.wantURL {
				t.Fatal("unexpected database configuration")
			}
			if cfg.PartitionBrowserSessions != tc.partitioned {
				t.Fatal("unexpected browser session mode")
			}
			if tc.name == "loads local file" && cfg.HTTPAddr != "127.0.0.1:9090" {
				t.Fatal("HTTP_ADDR was not loaded from .env")
			}
		})
	}
}
