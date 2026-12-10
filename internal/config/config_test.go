package config

import (
	"testing"
)

func TestLoad(t *testing.T) {
	t.Run("valid port", func(t *testing.T) {
		t.Setenv("PORT", "8080")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() returned an unexpected error: %v", err)
		}

		if cfg.Port != 8080 {
			t.Errorf("Port = %d, want 8080", cfg.Port)
		}
	})

	t.Run("custom port", func(t *testing.T) {
		t.Setenv("PORT", "9090")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() returned an unexpected error: %v", err)
		}

		if cfg.Port != 9090 {
			t.Errorf("Port = %d, want 9090", cfg.Port)
		}
	})

	t.Run("invalid port", func(t *testing.T) {
		t.Setenv("PORT", "banana")

		_, err := Load()
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
	})

	t.Run("empty port", func(t *testing.T) {
		t.Setenv("PORT", "")

		_, err := Load()
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
	})
}

func TestLoadPortRange(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    int
		wantErr bool
	}{
		{name: "minimum", value: "1", want: 1},
		{name: "maximum", value: "65535", want: 65535},
		{name: "negative", value: "-1", wantErr: true},
		{name: "zero", value: "0", wantErr: true},
		{name: "above maximum", value: "65536", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PORT", tt.value)

			cfg, err := Load()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() returned an unexpected error: %v", err)
			}
			if cfg.Port != tt.want {
				t.Errorf("Port = %d, want %d", cfg.Port, tt.want)
			}
		})
	}
}
