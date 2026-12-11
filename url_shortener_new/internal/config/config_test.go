package config

import "testing"

func TestConfig(t *testing.T) {
	tests := []struct {
		name      string
		env       map[string]string
		wantError bool
	}{{
		name: "Valid DATABASE_URL",
		env: map[string]string{
			"DATABASE_URL": "postgres://user:pass@localhost:5432/mydb?sslmode=disable",
		},
		wantError: false,
	}, {
		name: "Invalid DATABASE_URL",
		env: map[string]string{
			"DATABASE_URL": "hola",
		},
		wantError: true,
	}, {
		name: "Missing DATABASE_URL",
		env: map[string]string{
			"DATABASE_URL": "",
		},
		wantError: true,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			_, err := Load()

			if (err != nil) != tt.wantError {
				t.Errorf("Error loading env vars %v", err)
			}
		})
	}
}
