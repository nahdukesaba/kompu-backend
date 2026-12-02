package repository

import (
	"strings"
	"testing"
)

func TestMemberQueryReadsPegawaiAndComputesProfileComplete(t *testing.T) {
	for _, required := range []string{
		"LEFT JOIN public.app_pegawai p",
		"COALESCE(p.full_name, '')",
		"COALESCE(p.phone, '')",
		"COALESCE(p.golongan, '')",
		"COALESCE(p.nip, '')",
		"COALESCE(p.nik, '')",
		"p.deleted_at IS NULL",
		"u.deleted_at IS NULL",
		"m.deleted_at IS NULL",
	} {
		if !strings.Contains(memberQuerySQL, required) {
			t.Fatalf("memberQuerySQL must contain %q", required)
		}
	}

	for _, forbidden := range []string{
		"u.full_name",
		"u.phone",
		"u.jabatan",
	} {
		if strings.Contains(memberQuerySQL, forbidden) {
			t.Fatalf("memberQuerySQL must not reference legacy column %q", forbidden)
		}
	}
}
