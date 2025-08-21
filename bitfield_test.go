package bitfield

import (
	"iter"
	"testing"
)

type roleAcc byte

const (
	raSuperAdmin roleAcc = iota
	raAdmin
	raUser
	raRead
	raWrite
	raDelete
)

func (roleAcc) Enums() iter.Seq[roleAcc] {
	return func(yield func(roleAcc) bool) {
		for _, ra := range []roleAcc{
			raSuperAdmin, raAdmin, raUser,
			raRead, raWrite, raDelete,
		} {
			if !yield(ra) {
				return
			}
		}
	}
}

var rolestr = map[roleAcc]string{
	raSuperAdmin: "super_admin",
	raAdmin:      "admin",
	raUser:       "user",
	raRead:       "read",
	raWrite:      "write",
	raDelete:     "delete",
}

func (r roleAcc) String() string {
	return rolestr[r]
}

var roles = []roleAcc{raSuperAdmin, raWrite, raRead, raDelete}

func TestBitfield(t *testing.T) {
	u := New[roleAcc](roles...)
	for _, role := range roles {
		if !u.Has(role) {
			t.Error("expected to have role:", role)
		}
	}
	if u.Value() != 57 {
		t.Error("expected to have value 57, got:", u.Value())
	}

	u.Include(raAdmin, raUser)

	if u.Value() != 63 {
		t.Error("expected to have value 57, got:", u.Value())
	}

	u.Exclude(raSuperAdmin, raAdmin, raDelete)

	if u.Value() != 28 {
		t.Error("expected to have value 28, got:", u.Value())
	}
}
