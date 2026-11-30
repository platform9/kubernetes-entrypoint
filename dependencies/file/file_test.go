package file

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"opendev.org/airship/kubernetes-entrypoint/mocks"
)

const (
	testLine       = "# credentials-marker: 3f9a0c"
	testConnection = "connection = mysql+pymysql://keystone:secret@mariadb/keystone"
)

func TestIsResolved(t *testing.T) {
	ep := mocks.NewEntrypoint()

	tests := []struct {
		name     string
		content  *string
		resolved bool
	}{
		{
			name:     "line at the top",
			content:  ptr(testLine + "\n[database]\n" + testConnection + "\n"),
			resolved: true,
		},
		{
			name:     "line in the middle",
			content:  ptr("[database]\n" + testLine + "\n" + testConnection + "\n"),
			resolved: true,
		},
		{
			name:     "last line without a line break",
			content:  ptr("[database]\n" + testConnection + "\n" + testLine),
			resolved: true,
		},
		{
			name:     "carriage returns",
			content:  ptr(testLine + "\r\n[database]\r\n" + testConnection + "\r\n"),
			resolved: true,
		},
		{
			name:    "old line",
			content: ptr("# credentials-marker: old\n[database]\n" + testConnection + "\n"),
		},
		{
			name:    "line with more after it",
			content: ptr(testLine + "0\n[database]\n" + testConnection + "\n"),
		},
		{
			name:    "line indented",
			content: ptr(" " + testLine + "\n[database]\n" + testConnection + "\n"),
		},
		{
			name:    "no line",
			content: ptr("[database]\n" + testConnection + "\n"),
		},
		{
			name:    "empty file",
			content: ptr(""),
		},
		{
			name: "no file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "database.conf")
			if tt.content != nil {
				if err := os.WriteFile(path, []byte(*tt.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			r := Resolver{Path: path, Line: testLine}

			got, err := r.IsResolved(context.TODO(), ep)
			if got != tt.resolved {
				t.Errorf("IsResolved() = %v, want %v (error %v)", got, tt.resolved, err)
			}
			if tt.resolved && err != nil {
				t.Errorf("IsResolved() error = %v, want none", err)
			}
			if !tt.resolved && err == nil {
				t.Error("IsResolved() returned no error for an unresolved file")
			}
			// The file holds the password: it may not reach the log
			// through the error.
			if err != nil && strings.Contains(err.Error(), "secret") {
				t.Errorf("IsResolved() error %q discloses the file", err)
			}
		})
	}
}

func TestString(t *testing.T) {
	s := Resolver{Path: "/etc/keystone/keystone.conf.d/database.conf", Line: testLine}.String()
	if strings.Contains(s, testLine) {
		t.Errorf("String() = %q, want it without the line", s)
	}
}

func TestFromEnv(t *testing.T) {
	const env = "TEST_DEPENDENCY_FILE"

	tests := []struct {
		name    string
		value   *string
		want    []Resolver
		wantErr bool
	}{
		{name: "unset", want: []Resolver{}},
		{name: "empty", value: ptr(" "), want: []Resolver{}},
		{
			name:  "two files",
			value: ptr(`[{"path":"/a","line":"# x"},{"path":"/b","line":"# y"}]`),
			want: []Resolver{
				{Path: "/a", Line: "# x"},
				{Path: "/b", Line: "# y"},
			},
		},
		{name: "not json", value: ptr("/a"), wantErr: true},
		{name: "no path", value: ptr(`[{"line":"# x"}]`), wantErr: true},
		{name: "no line", value: ptr(`[{"path":"/a"}]`), wantErr: true},
		{name: "line break in the line", value: ptr(`[{"path":"/a","line":"# x\n# y"}]`), wantErr: true},
		{name: "unknown field", value: ptr(`[{"path":"/a","line":"# x","timeout":10}]`), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.value != nil {
				t.Setenv(env, *tt.value)
			} else {
				os.Unsetenv(env)
			}

			got, err := fromEnv(env)
			if (err != nil) != tt.wantErr {
				t.Fatalf("fromEnv() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("fromEnv() = %+v, want %+v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("fromEnv()[%d] = %+v, want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func ptr(s string) *string {
	return &s
}
