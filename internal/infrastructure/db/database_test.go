package db

import "testing"

func TestDialectorFromDSN(t *testing.T) {
	tests := []struct {
		name       string
		dsn        string
		displayDSN string
		wantErr    bool
	}{
		{
			name:       "sqlite relative file",
			dsn:        "sqlite://coding-plan.db",
			displayDSN: "sqlite://coding-plan.db",
		},
		{
			name:       "sqlite absolute file",
			dsn:        "sqlite:///tmp/coding-plan.db",
			displayDSN: "sqlite:///tmp/coding-plan.db",
		},
		{
			name:       "postgres redacts password",
			dsn:        "postgres://demo:secret@localhost:5432/coding_plan?sslmode=disable",
			displayDSN: "postgres://demo:******@localhost:5432/coding_plan?sslmode=disable",
		},
		{
			name:       "postgresql scheme is accepted",
			dsn:        "postgresql://demo@localhost:5432/coding_plan?sslmode=disable",
			displayDSN: "postgresql://demo@localhost:5432/coding_plan?sslmode=disable",
		},
		{
			name:    "reject unsupported scheme",
			dsn:     "mysql://root:secret@localhost/app",
			wantErr: true,
		},
		{
			name:    "reject empty sqlite path",
			dsn:     "sqlite://",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dialector, displayDSN, err := dialectorFromDSN(tt.dsn)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if dialector == nil {
				t.Fatalf("expected dialector, got nil")
			}
			if displayDSN != tt.displayDSN {
				t.Fatalf("expected display dsn %q, got %q", tt.displayDSN, displayDSN)
			}
		})
	}
}
