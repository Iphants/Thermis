package tools

import (
	"testing"

	"thermis-backend/internal/types"
)

func loadTestRules(t *testing.T) []PlaybookRule {
	t.Helper()
	rules, err := LoadPlaybook("../../playbook.json")
	if err != nil {
		t.Fatalf("load playbook: %v", err)
	}
	if len(rules) != 19 {
		t.Fatalf("want 19 rules, got %d", len(rules))
	}
	return rules
}

func ruleByID(t *testing.T, rules []PlaybookRule, id string) PlaybookRule {
	t.Helper()
	for _, r := range rules {
		if r.RuleID == id {
			return r
		}
	}
	t.Fatalf("rule %s not found", id)
	return PlaybookRule{}
}

func TestDeterministicTools_NoFalsePositivesAndViolations(t *testing.T) {
	rules := loadTestRules(t)

	// PB-01: compliant vs violated
	if res := HitungBatas(types.Clause{Text: "Pembayaran paling lambat 30 hari kalender."}, ruleByID(t, rules, "PB-01")); res.Violated {
		t.Fatalf("PB-01 false positive on 30 days: %+v", res)
	}
	if res := HitungBatas(types.Clause{Text: "Pembayaran paling lambat 60 (enam puluh) hari kalender."}, ruleByID(t, rules, "PB-01")); !res.Violated {
		t.Fatalf("PB-01 missed 60 days: %+v", res)
	}

	// PB-02: daily 1% capped at 10% must violate max 5%; capped at 5% must pass
	if res := HitungBatas(types.Clause{Text: "Denda 1% per hari hingga maksimal 10%."}, ruleByID(t, rules, "PB-02")); !res.Violated {
		t.Fatalf("PB-02 missed 10%% cap: %+v", res)
	}
	if res := HitungBatas(types.Clause{Text: "Denda 0,5% per hari hingga maksimal 5%."}, ruleByID(t, rules, "PB-02")); res.Violated {
		t.Fatalf("PB-02 false positive on 5%% cap: %+v", res)
	}

	// PB-04: auto-renewal
	if res := HitungBatas(types.Clause{Text: "Perjanjian mengalami perpanjangan otomatis 12 bulan."}, ruleByID(t, rules, "PB-04")); !res.Violated {
		t.Fatalf("PB-04 missed auto-renewal: %+v", res)
	}
	if res := HitungBatas(types.Clause{Text: "Perpanjangan berdasarkan kesepakatan tertulis."}, ruleByID(t, rules, "PB-04")); res.Violated {
		t.Fatalf("PB-04 false positive: %+v", res)
	}

	// PB-05: min_days termination notice
	if res := HitungBatas(types.Clause{Text: "Pengakhiran sepihak dengan pemberitahuan tertulis 7 hari."}, ruleByID(t, rules, "PB-05")); !res.Violated {
		t.Fatalf("PB-05 missed 7 days (<30): %+v", res)
	}
	if res := HitungBatas(types.Clause{Text: "Pengakhiran sepihak dengan pemberitahuan tertulis 30 hari."}, ruleByID(t, rules, "PB-05")); res.Violated {
		t.Fatalf("PB-05 false positive on 30 days: %+v", res)
	}

	// PB-09: force majeure notice max 14 days
	if res := HitungBatas(types.Clause{Text: "Pemberitahuan keadaan kahar paling lambat 30 hari."}, ruleByID(t, rules, "PB-09")); !res.Violated {
		t.Fatalf("PB-09 missed 30 days (>14): %+v", res)
	}
	if res := HitungBatas(types.Clause{Text: "Pemberitahuan keadaan kahar paling lambat 14 hari."}, ruleByID(t, rules, "PB-09")); res.Violated {
		t.Fatalf("PB-09 false positive on 14 days: %+v", res)
	}

	// PB-02: daily 0,5% without any cap must be flagged
	if res := HitungBatas(types.Clause{Text: "Penyedia dikenakan denda keterlambatan sebesar 0,5% dari Nilai Kontrak per hari."}, ruleByID(t, rules, "PB-02")); !res.Violated {
		t.Fatalf("PB-02 missed uncapped daily penalty: %+v", res)
	}

	// PB-10: date order (ISO, DD/MM/YYYY, DD-MM-YYYY, Indonesian month names)
	if res := CekTanggal(types.Clause{Text: "Berlaku 2027-06-01 dan berakhir 2027-01-01."}); !res.Violated {
		t.Fatalf("expected inverted date violation: %+v", res)
	}
	if res := CekTanggal(types.Clause{Text: "Berlaku 2027-01-01 dan berakhir 2027-12-31."}); res.Violated {
		t.Fatalf("false positive on valid date range: %+v", res)
	}
	if res := CekTanggal(types.Clause{Text: "Berlaku 31/12/2027 dan berakhir 01/01/2027."}); !res.Violated {
		t.Fatalf("expected DD/MM/YYYY inverted date violation: %+v", res)
	}
	if res := CekTanggal(types.Clause{Text: "Berlaku 31-12-2027 dan berakhir 01-01-2027."}); !res.Violated {
		t.Fatalf("expected DD-MM-YYYY inverted date violation: %+v", res)
	}
	if res := CekTanggal(types.Clause{Text: "Berlaku 1 Agustus 2027 sampai dengan 1 Januari 2027."}); !res.Violated {
		t.Fatalf("expected Indonesian month inverted date violation: %+v", res)
	}
	if res := CekTanggal(types.Clause{Text: "Berlaku 1 Januari 2027 sampai dengan 31 Desember 2027."}); res.Violated {
		t.Fatalf("false positive on valid Indonesian dates: %+v", res)
	}
}

func TestPositionVariantPB01(t *testing.T) {
	rules := loadTestRules(t)
	base := ruleByID(t, rules, "PB-01")

	// Kantor sebagai pembayar: minta tempo minimal 30 Hari Kerja.
	pembayar := base.ForPosition("pembayar")
	if pembayar.MinDays == nil || *pembayar.MinDays != 30 || pembayar.MaxDays != nil || pembayar.DayBasis != "kerja" {
		t.Fatalf("unexpected pembayar variant: %+v", pembayar)
	}
	if res := HitungBatas(types.Clause{Text: "Pembayaran paling lambat 15 (lima belas) Hari Kerja setelah invoice diterima."}, pembayar); !res.Violated {
		t.Fatalf("pembayar: 15 hari kerja should violate min 30: %+v", res)
	}
	if res := HitungBatas(types.Clause{Text: "Pembayaran paling lambat 30 (tiga puluh) Hari Kerja setelah invoice diterima."}, pembayar); res.Violated {
		t.Fatalf("pembayar: 30 hari kerja should pass: %+v", res)
	}
	if res := HitungBatas(types.Clause{Text: "Pembayaran paling lambat 30 (tiga puluh) hari kalender setelah invoice diterima."}, pembayar); !res.Violated || !res.Uncertain {
		t.Fatalf("pembayar: hari kalender should be flagged as basis mismatch: %+v", res)
	}

	// Kantor sebagai penerima pembayaran: minta jatuh tempo maksimal 30 hari kalender.
	penerima := base.ForPosition("penerima_pembayaran")
	if penerima.MaxDays == nil || *penerima.MaxDays != 30 || penerima.MinDays != nil || penerima.DayBasis != "kalender" {
		t.Fatalf("unexpected penerima variant: %+v", penerima)
	}
	if res := HitungBatas(types.Clause{Text: "Pembayaran paling lambat 30 (tiga puluh) hari kalender setelah invoice diterima."}, penerima); res.Violated {
		t.Fatalf("penerima: 30 hari kalender should pass: %+v", res)
	}
	if res := HitungBatas(types.Clause{Text: "Pembayaran paling lambat 60 (enam puluh) hari kalender setelah invoice diterima."}, penerima); !res.Violated {
		t.Fatalf("penerima: 60 hari kalender should violate max 30: %+v", res)
	}
	if res := HitungBatas(types.Clause{Text: "Pembayaran paling lambat 30 (tiga puluh) hari kerja setelah invoice diterima."}, penerima); !res.Violated || !res.Uncertain {
		t.Fatalf("penerima: hari kerja should be flagged as basis mismatch: %+v", res)
	}

	// Posisi kosong/tidak dikenal tetap memakai aturan dasar (kompatibel).
	if got := base.ForPosition(""); got.MaxDays == nil || got.DayBasis != "" {
		t.Fatalf("empty position should keep base rule: %+v", got)
	}

	// CekPlaybook meneruskan posisi ke resolusi varian.
	c := types.Clause{Heading: "Pasal 1 — Pembayaran", Text: "Pembayaran dilakukan paling lambat 30 Hari Kerja setelah invoice diterima."}
	matched := CekPlaybook(c, rules, "pembayar")
	found := false
	for _, r := range matched {
		if r.RuleID == "PB-01" {
			found = true
			if r.MinDays == nil || *r.MinDays != 30 || r.DayBasis != "kerja" {
				t.Fatalf("CekPlaybook did not resolve pembayar variant: %+v", r)
			}
		}
	}
	if !found {
		t.Fatal("CekPlaybook did not match PB-01")
	}
}
