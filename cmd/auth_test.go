package cmd

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/srz-zumix/gali/internal/gcalendar"
)

type authStatusWriter struct {
	bytes.Buffer
	writes int
	failAt int
	err    error
}

func (w *authStatusWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.writes == w.failAt {
		return 0, w.err
	}
	return w.Buffer.Write(p)
}

func TestWriteAuthStatus(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLOUDSDK_CONFIG", dir)
	if err := os.WriteFile(filepath.Join(dir, "application_default_credentials.json"), []byte(`{"quota_project_id":"my-project"}`), 0600); err != nil {
		t.Fatal(err)
	}

	writeErr := errors.New("write failed")
	for _, tt := range []struct {
		name    string
		mode    string
		failAt  int
		want    string
		wantErr bool
	}{
		{"account write fails", gcalendar.AuthModeADC, 1, "", true},
		{"quota project write fails", gcalendar.AuthModeADC, 2, "Logged in as user@example.com\n", true},
		{"ADC output", gcalendar.AuthModeADC, 0, "Logged in as user@example.com\nQuota project: my-project\n", false},
		{"OAuth output", gcalendar.AuthModeOAuthClient, 0, "Logged in as user@example.com\n", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := &authStatusWriter{failAt: tt.failAt, err: writeErr}
			err := writeAuthStatus(out, &gcalendar.AuthStatus{Mode: tt.mode, Account: "user@example.com"})
			if tt.wantErr && !errors.Is(err, writeErr) {
				t.Fatalf("writeAuthStatus() error = %v, want %v", err, writeErr)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("writeAuthStatus() error = %v", err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}
