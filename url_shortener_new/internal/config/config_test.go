package config

import "testing"

func TestConfig(t *testing.T) {
	tests := []struct {
		name      string
		env       map[string]string
		wantError bool
	}{{
		name: "Check DATABASE_URL is present",
		env: map[string]string{
			"DATABASE_URL": "hola",
		},
		wantError: false,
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
