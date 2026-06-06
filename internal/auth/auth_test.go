package auth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseCookieString(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantErr bool
		want    Cookies
	}{
		{
			name:    "valid all three",
			raw:     "z_c0=abc123; _xsrf=xsrf456; d_c0=dc789",
			wantErr: false,
			want:    Cookies{ZC0: "abc123", XSRF: "xsrf456", DC0: "dc789"},
		},
		{
			name:    "missing z_c0",
			raw:     "_xsrf=xsrf456; d_c0=dc789",
			wantErr: true,
		},
		{
			name:    "missing _xsrf",
			raw:     "z_c0=abc123; d_c0=dc789",
			wantErr: true,
		},
		{
			name:    "missing d_c0",
			raw:     "z_c0=abc123; _xsrf=xsrf456",
			wantErr: true,
		},
		{
			name:    "extra whitespace",
			raw:     "  z_c0 = abc ; _xsrf = xx ; d_c0 = dd ",
			wantErr: false,
			want:    Cookies{ZC0: "abc", XSRF: "xx", DC0: "dd"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseCookieString(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ZC0 != tc.want.ZC0 || got.XSRF != tc.want.XSRF || got.DC0 != tc.want.DC0 {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestCookiesIsValid(t *testing.T) {
	tests := []struct {
		c    Cookies
		want bool
	}{
		{Cookies{"a", "b", "c"}, true},
		{Cookies{"", "b", "c"}, false},
		{Cookies{"a", "", "c"}, false},
		{Cookies{"a", "b", ""}, false},
	}
	for _, tc := range tests {
		if got := tc.c.IsValid(); got != tc.want {
			t.Errorf("IsValid(%+v) = %v, want %v", tc.c, got, tc.want)
		}
	}
}

func TestCookiesString(t *testing.T) {
	c := Cookies{ZC0: "z", XSRF: "x", DC0: "d"}
	got := c.String()
	want := "z_c0=z; _xsrf=x; d_c0=d"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir) // Windows uses USERPROFILE

	// Ensure config dir is inside temp dir
	if err := os.MkdirAll(filepath.Join(dir, ".zhihu-cli"), 0700); err != nil {
		t.Fatal(err)
	}

	c := &Cookies{ZC0: "z123", XSRF: "xsrf", DC0: "dc0"}
	if err := c.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if *got != *c {
		t.Errorf("loaded %+v, want %+v", got, c)
	}
}

func TestLoadNotExist(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir) // Windows uses USERPROFILE

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing cookie file")
	}
}

func TestClear(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir) // Windows uses USERPROFILE
	_ = os.MkdirAll(filepath.Join(dir, ".zhihu-cli"), 0700)

	c := &Cookies{ZC0: "z", XSRF: "x", DC0: "d"}
	_ = c.Save()

	if err := Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if err := Clear(); err != nil {
		t.Fatalf("Clear on empty should not error: %v", err)
	}
}
