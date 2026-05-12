package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestAppErrorHelpers(t *testing.T) {
	base := errors.New("db failed")
	err := Wrap(KindConflict, "already exists", base)

	if !errors.Is(err, base) {
		t.Fatal("wrapped error must unwrap base error")
	}
	if KindOf(err) != KindConflict {
		t.Fatalf("kind = %s", KindOf(err))
	}
	if MessageOf(err) != "already exists" {
		t.Fatalf("message = %s", MessageOf(err))
	}
	if KindOf(errors.New("plain")) != KindInternal {
		t.Fatal("plain error must map to internal")
	}
	if MessageOf(errors.New("plain")) != "internal server error" {
		t.Fatal("plain error must not leak internals")
	}
	if (&AppError{}).Error() != "" {
		t.Fatal("empty app error must render empty message")
	}
}

func TestNewUUIDShape(t *testing.T) {
	id, err := NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	if len(id) != 36 {
		t.Fatalf("uuid len = %d", len(id))
	}
	if !strings.Contains(id, "-4") {
		t.Fatalf("uuid does not look like v4: %s", id)
	}
}
