package credential

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestOpen(t *testing.T) {
	t.Run("returns the auto store", func(t *testing.T) {
		store, err := Open()
		if err != nil {
			t.Fatalf("Open() error: %v", err)
		}

		if _, ok := store.(*autoStore); !ok {
			t.Errorf("Open() = %T, want *autoStore", store)
		}
	})
}

func TestStorageWarning(t *testing.T) {
	cases := []struct {
		name       string
		keyringErr error
		path       string
		want       string
	}{
		{name: "silent on a healthy keyring", keyringErr: nil, path: "/tmp/key", want: ""},
		{
			name:       "silent when no key is stored",
			keyringErr: keyring.ErrNotFound,
			path:       "/tmp/key",
			want:       "",
		},
		{
			name:       "names the fallback path",
			keyringErr: errors.New("dbus unavailable"),
			path:       "/tmp/key",
			want:       "/tmp/key",
		},
		{
			name:       "falls back to a generic message",
			keyringErr: errors.New("dbus unavailable"),
			want:       "user-only file",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := storageWarning(tt.keyringErr, tt.path)

			if tt.want == "" {
				if got != "" {
					t.Errorf("storageWarning() = %q, want silence", got)
				}

				return
			}

			if !strings.Contains(got, tt.want) {
				t.Errorf("storageWarning() = %q, want it to contain %q", got, tt.want)
			}
		})
	}
}

func TestFileStore(t *testing.T) {
	t.Run("round trips a key", func(t *testing.T) {
		store := NewFileStoreAt(filepath.Join(t.TempDir(), "api_key"))

		if err := store.Delete(); err != nil {
			t.Fatalf("Delete() before Save error: %v", err)
		}

		if _, err := store.Load(); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Load() before Save error = %v, want ErrNotFound", err)
		}

		if err := store.Save("  file-key  "); err != nil {
			t.Fatalf("Save() error: %v", err)
		}

		key, err := store.Load()
		if err != nil {
			t.Fatalf("Load() error: %v", err)
		}

		if key != "file-key" {
			t.Errorf("Load() = %q, want file-key", key)
		}

		if err := store.Delete(); err != nil {
			t.Fatalf("Delete() error: %v", err)
		}

		if _, err := store.Load(); !errors.Is(err, ErrNotFound) {
			t.Errorf("Load() after Delete error = %v, want ErrNotFound", err)
		}
	})

	t.Run("rejects an empty key", func(t *testing.T) {
		if err := NewFileStoreAt(filepath.Join(t.TempDir(), "api_key")).Save(" "); !errors.Is(
			err,
			ErrEmptyKey,
		) {
			t.Errorf("Save() error = %v, want ErrEmptyKey", err)
		}
	})
}

func TestConfigFilePath(t *testing.T) {
	t.Run("uses the lookwish config directory", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

		path, err := configFilePath()
		if err != nil {
			t.Fatalf("configFilePath() error: %v", err)
		}

		if !strings.HasSuffix(path, filepath.Join("lookwish", "nanogpt_api_key")) {
			t.Errorf("path = %q, want the lookwish config directory", path)
		}
	})
}

func TestAutoStore(t *testing.T) {
	t.Run("loads from the first store that has a key", func(t *testing.T) {
		first := &fakeStore{}
		second := &fakeStore{key: "second"}
		store := newAutoStore(first, second)

		key, err := store.Load()
		if err != nil {
			t.Fatalf("Load() error: %v", err)
		}

		if key != "second" {
			t.Errorf("Load() = %q, want second", key)
		}
	})

	t.Run("saves to the first store and clears later ones", func(t *testing.T) {
		first := &fakeStore{}
		second := &fakeStore{key: "stale"}
		store := newAutoStore(first, second)

		if err := store.Save("fresh"); err != nil {
			t.Fatalf("Save() error: %v", err)
		}

		if first.key != "fresh" {
			t.Errorf("first key = %q, want fresh", first.key)
		}

		if second.deleted != true {
			t.Error("second store was not cleared")
		}
	})

	t.Run("deletes from every store", func(t *testing.T) {
		first := &fakeStore{key: "one"}
		second := &fakeStore{key: "two"}
		store := newAutoStore(first, second)

		if err := store.Delete(); err != nil {
			t.Fatalf("Delete() error: %v", err)
		}

		if first.deleted != true || second.deleted != true {
			t.Errorf("deleted = %t/%t, want both", first.deleted, second.deleted)
		}
	})
}

type fakeStore struct {
	key     string
	deleted bool
}

func (s *fakeStore) Load() (string, error) {
	if s.key == "" {
		return "", ErrNotFound
	}

	return s.key, nil
}

func (s *fakeStore) Save(key string) error {
	s.key = key

	return nil
}

func (s *fakeStore) Delete() error {
	s.key = ""
	s.deleted = true

	return nil
}
