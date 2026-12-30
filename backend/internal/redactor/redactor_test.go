package redactor

import (
	"strings"
	"testing"
)

func TestRedactAndRestore_AllPatterns(t *testing.T) {
	s := NewSession()
	raw := "PT Maju Jaya, NPWP 01.234.567.8-901.000, email legal@majujaya.co.id, HP 0812-3456-7890, rek 123456789012. Email lagi: legal@majujaya.co.id."

	redacted := s.Redact(raw)
	for _, secret := range []string{"PT Maju Jaya", "01.234.567.8-901.000", "legal@majujaya.co.id", "0812-3456-7890", "123456789012"} {
		if strings.Contains(redacted, secret) {
			t.Fatalf("secret leaked (%q) in %q", secret, redacted)
		}
	}
	if s.Count() != 5 {
		t.Fatalf("want 5 unique redactions, got %d (%s)", s.Count(), redacted)
	}
	if got := s.Restore(redacted); got != raw {
		t.Fatalf("restore mismatch:\ngot:  %q\nwant: %q", got, raw)
	}
}

func TestRedact_NonSensitiveUnchanged(t *testing.T) {
	s := NewSession()
	raw := "Pembayaran dilakukan paling lambat 30 (tiga puluh) hari kalender setelah invoice diterima."
	if got := s.Redact(raw); got != raw || s.Count() != 0 {
		t.Fatalf("unexpected redaction: count=%d got=%q", s.Count(), got)
	}
}
