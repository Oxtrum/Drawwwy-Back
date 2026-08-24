package projects

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestNewPublicIDUsesTheExpectedPublicFormat(t *testing.T) {
	first, err := newPublicID()
	if err != nil {
		t.Fatal(err)
	}
	second, err := newPublicID()
	if err != nil {
		t.Fatal(err)
	}
	if !validPublicID(first) || !validPublicID(second) {
		t.Fatalf("generated invalid public IDs: %q, %q", first, second)
	}
	if first == second {
		t.Fatal("generated duplicate public IDs")
	}
}

func TestValidPublicIDRejectsUnexpectedInput(t *testing.T) {
	for _, value := range []string{"", "short", "abcdefghijklmnopq", "abcdefghijklmnop/", "abcdefghijklmnop "} {
		if validPublicID(value) {
			t.Fatalf("expected %q to be rejected", value)
		}
	}
}

func TestIsPublicIDCollisionOnlyMatchesThePublicIDConstraint(t *testing.T) {
	collision := &pgconn.PgError{Code: "23505", ConstraintName: publicIDUniqueIndex}
	if !isPublicIDCollision(collision) {
		t.Fatal("expected public ID unique violation to be retried")
	}
	if isPublicIDCollision(&pgconn.PgError{Code: "23505", ConstraintName: "projects_pkey"}) {
		t.Fatal("unexpected unique violation must not be retried")
	}
	if isPublicIDCollision(errors.New("network failure")) {
		t.Fatal("non-database errors must not be treated as collisions")
	}
}
