package exportutil

import (
	"testing"
	"time"
)

func TestFormatTime(t *testing.T) {
	value := time.Date(2026, 5, 8, 10, 11, 12, 0, time.Local)
	if FormatTime(value) != "2026-05-08 10:11:12" {
		t.Fatalf("unexpected time text: %s", FormatTime(value))
	}
	if FormatTime(time.Time{}) != "" {
		t.Fatal("zero time should be empty")
	}
}

func TestFormatTimePtr(t *testing.T) {
	if FormatTimePtr(nil) != "" {
		t.Fatal("nil time pointer should be empty")
	}
	value := time.Date(2026, 5, 8, 10, 11, 12, 0, time.Local)
	if FormatTimePtr(&value) != "2026-05-08 10:11:12" {
		t.Fatalf("unexpected time pointer text: %s", FormatTimePtr(&value))
	}
}

func TestBoolText(t *testing.T) {
	if BoolText(true) != "是" || BoolText(false) != "否" {
		t.Fatalf("unexpected bool text: true=%s false=%s", BoolText(true), BoolText(false))
	}
}

func TestMapLabel(t *testing.T) {
	labels := map[string]string{"0": "正常", "1": "停用"}
	if MapLabel(" 0 ", labels) != "正常" {
		t.Fatalf("label should be mapped")
	}
	if MapLabel("2", labels) != "2" {
		t.Fatalf("unknown label should keep source")
	}
}
