package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("Load() with no DATABASE_URL: want an error")
	}

	t.Setenv("DATABASE_URL", "postgres://area:area@localhost:5432/area")
	c, err := Load()
	if err != nil || c.DatabaseURL != "postgres://area:area@localhost:5432/area" {
		t.Fatalf("Load() = %+v, %v", c, err)
	}
}
