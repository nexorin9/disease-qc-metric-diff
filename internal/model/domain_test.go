package model

import (
	"errors"
	"strings"
	"testing"
)

func TestEntityKey_Normalize(t *testing.T) {
	k, err := (EntityKey{DeptCode: " 0301 ", IndicatorCode: " mer-tq-05 ", Period: "2026-08", CaliberVersion: " 2021.1 "}).Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if k.DeptCode != "0301" || k.IndicatorCode != "MER-TQ-05" || k.CaliberVersion != "2021.1" {
		t.Fatalf("unexpected key: %+v", k)
	}
	if _, err := (EntityKey{DeptCode: "0301", IndicatorCode: "X", Period: "2026-13", CaliberVersion: "2021.1"}).Normalize(); err == nil {
		t.Fatal("month 13 should be rejected")
	}
}

func TestStatus_IllegalTransition_Rejected(t *testing.T) {
	if !CanTransition(StatusDetected, StatusPendingReview) {
		t.Fatal("detected -> pending_review should be legal")
	}
	if CanTransition(StatusConfirmed, StatusDetected) {
		t.Fatal("confirmed -> detected must be rejected")
	}
	if !errors.Is(ErrIllegalTransition, ErrIllegalTransition) {
		t.Fatal("sentinel error")
	}
}

func TestAnomaly_Enum_Complete(t *testing.T) {
	if len(AnomalyKinds) != 6 {
		t.Fatalf("expected 6 anomaly kinds, got %d", len(AnomalyKinds))
	}
	for _, k := range AnomalyKinds {
		if !IsAnomalyKind(k) || strings.TrimSpace(k) == "" {
			t.Fatalf("invalid anomaly kind %q", k)
		}
	}
}
