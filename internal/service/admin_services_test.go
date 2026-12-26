package service

import (
	"testing"

	"samplegadai-backend/internal/model"

	"github.com/google/uuid"
)

func TestResolveNewUserBranch(t *testing.T) {
	own, other := uuid.New(), uuid.New()
	owner := &model.User{Role: "SUPER_ADMIN", IsActive: true}
	manager := &model.User{Role: "MANAGER", BranchID: &own, IsActive: true}

	cases := []struct {
		name      string
		actor     *model.User
		role      string
		requested *uuid.UUID
		want      *uuid.UUID
		wantErr   bool
	}{
		{"owner bebas memilih role dan cabang", owner, "MANAGER", &other, &other, false},
		{"owner boleh membuat akun pusat", owner, "SUPER_ADMIN", nil, nil, false},
		{"manager menambah kasir cabangnya", manager, "CASHIER", &own, &own, false},
		{"cabang kosong diisi cabang manager", manager, "APPRAISER", nil, &own, false},
		{"manager tidak boleh ke cabang lain", manager, "CASHIER", &other, nil, true},
		{"manager tidak boleh membuat owner", manager, "SUPER_ADMIN", &own, nil, true},
		{"manager tidak boleh membuat manager", manager, "MANAGER", &own, nil, true},
		{"manager tanpa cabang ditolak", &model.User{Role: "MANAGER", IsActive: true}, "CASHIER", nil, nil, true},
		{"manager nonaktif ditolak", &model.User{Role: "MANAGER", BranchID: &own}, "CASHIER", &own, nil, true},
		{"kasir ditolak", &model.User{Role: "CASHIER", BranchID: &own, IsActive: true}, "CASHIER", &own, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveNewUserBranch(tc.actor, tc.role, tc.requested)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if err == nil && ((got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want)) {
				t.Fatalf("cabang = %v, seharusnya %v", got, tc.want)
			}
		})
	}
}
