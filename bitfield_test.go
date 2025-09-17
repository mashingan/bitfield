package bitfield

import (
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

func (roleAcc) Enums() []roleAcc {
	return []roleAcc{
		raSuperAdmin, raAdmin, raUser,
		raRead, raWrite, raDelete,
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
	u := New(roles...)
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

	u = From[roleAcc](3)
	if len(u.Sets()) != 2 || (!u.Has(raSuperAdmin) && !u.Has(raAdmin)) {
		t.Error("expected to have [super_admin admin] sets, got:", u.Sets())
	}
}
