package profile

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateInstanceURL(t *testing.T) {
	cases := []struct {
		name    string
		url     string
		want    string
		wantErr bool
	}{
		{name: "empty", url: ""},
		{name: "canonical https", url: "https://memos.example.com", want: "https://memos.example.com"},
		{name: "trim spaces and trailing slash", url: "  https://memos.example.com/app/  ", want: "https://memos.example.com/app"},
		{name: "http with port", url: "http://localhost:8080/", want: "http://localhost:8080"},
		{name: "missing scheme", url: "memos.example.com", wantErr: true},
		{name: "unsupported scheme", url: "ftp://memos.example.com", wantErr: true},
		{name: "missing host", url: "https:///memos", wantErr: true},
		{name: "credentials", url: "https://user:pass@memos.example.com", wantErr: true},
		{name: "query", url: "https://memos.example.com?tenant=one", wantErr: true},
		{name: "fragment", url: "https://memos.example.com/#top", wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := &Profile{Data: t.TempDir(), Driver: "sqlite", InstanceURL: c.url}
			err := p.Validate()
			if c.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, c.want, p.InstanceURL)
		})
	}
}

func TestValidateRejectsDemoWithNonSQLiteDriver(t *testing.T) {
	p := &Profile{Demo: true, Driver: "postgres", Data: t.TempDir()}
	require.ErrorContains(t, p.Validate(), "demo mode requires the sqlite database driver")
}

func TestValidateBasePath(t *testing.T) {
	tests := []struct {
		path, instanceURL, wantPath, wantURL string
	}{
		{"/", "https://example.com", "", "https://example.com"},
		{"/memos", "", "/memos", ""},
		{"/tools/notes/", "https://example.com", "/tools/notes", "https://example.com/tools/notes"},
		{"/tools/notes", "https://example.com/tools/notes/", "/tools/notes", "https://example.com/tools/notes"},
		{"/team/笔记", "https://example.com", "/team/%E7%AC%94%E8%AE%B0", "https://example.com/team/%E7%AC%94%E8%AE%B0"},
	}
	for _, tt := range tests {
		t.Run(tt.path+" "+tt.instanceURL, func(t *testing.T) {
			p := &Profile{Data: t.TempDir(), Driver: "sqlite", BasePath: tt.path, InstanceURL: tt.instanceURL}
			require.NoError(t, p.Validate())
			require.Equal(t, tt.wantPath, p.BasePath)
			require.Equal(t, tt.wantURL, p.InstanceURL)
		})
	}

	for _, invalid := range []string{"notes", "//notes", "/two//levels", "/notes?query", "/notes#fragment", "/notes/..", "/a/%2e", "/a%2fb", "/%0a", "/broken%"} {
		t.Run(invalid, func(t *testing.T) {
			p := &Profile{Data: t.TempDir(), Driver: "sqlite", BasePath: invalid}
			require.Error(t, p.Validate())
		})
	}
	p := &Profile{Data: t.TempDir(), Driver: "sqlite", BasePath: "/notes", InstanceURL: "https://example.com/other"}
	require.ErrorContains(t, p.Validate(), "instance URL path must match base path")
}
