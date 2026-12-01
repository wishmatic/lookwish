package cli

import (
	"testing"

	"github.com/wishmatic/lookwish/internal/credential"
)

type memoryStore struct {
	key string
}

func (s memoryStore) Load() (string, error) {
	if s.key == "" {
		return "", credential.ErrNotFound
	}

	return s.key, nil
}

func (s memoryStore) Save(string) error {
	return nil
}

func (s memoryStore) Delete() error {
	return nil
}

func TestNanoClient(t *testing.T) {
	t.Run("suggests the auth login syntax", func(t *testing.T) {
		_, err := NanoClient(Deps{Credentials: memoryStore{}})
		if err == nil {
			t.Fatal("NanoClient() error = nil, want a login hint")
		}

		want := "not logged in: run `lookwish auth login`"
		if err.Error() != want {
			t.Errorf("NanoClient() error = %q, want %q", err, want)
		}
	})

	t.Run("accepts a stored key", func(t *testing.T) {
		client, err := NanoClient(Deps{Credentials: memoryStore{key: "stored-key"}})
		if err != nil {
			t.Fatalf("NanoClient() error: %v", err)
		}

		if client == nil {
			t.Error("NanoClient() = nil, want a client")
		}
	})
}
