package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string // empty: Load must fail
	}{
		{
			name: "DATABASE_URL wins",
			env:  map[string]string{"DATABASE_URL": "postgres://u:p@db:5432/area", "POSTGRES_USER": "ignored"},
			want: "postgres://u:p@db:5432/area",
		},
		{
			name: "no credentials is an error",
			env:  map[string]string{},
		},
		{
			name: "no password is an error",
			env:  map[string]string{"POSTGRES_USER": "bob"},
		},
		{
			name: "no database name is an error",
			env:  map[string]string{"POSTGRES_USER": "bob", "POSTGRES_PASSWORD": "pw"},
		},
		{
			name: "built from POSTGRES_*, password escaped",
			env:  map[string]string{"POSTGRES_USER": "bob", "POSTGRES_PASSWORD": "p@ss/w:rd", "POSTGRES_DB": "dev"},
			want: "postgres://bob:p%40ss%2Fw%3Ard@localhost:5432/dev",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, k := range []string{"DATABASE_URL", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB"} {
				t.Setenv(k, tt.env[k])
			}
			c, err := Load()
			if tt.want == "" {
				if err == nil {
					t.Fatalf("Load() = %q, want an error", c.DatabaseURL)
				}
				return
			}
			if err != nil || c.DatabaseURL != tt.want {
				t.Fatalf("Load() = %q, %v; want %q", c.DatabaseURL, err, tt.want)
			}
		})
	}
}
