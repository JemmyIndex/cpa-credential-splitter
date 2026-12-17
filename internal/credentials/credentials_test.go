package credentials

import "testing"

func TestParseSectionsAndSort(t *testing.T) {
	input := "第2张\n{\"type\":\"codex\",\"access_token\":\"eyJabc.def.ghi\"}\n\n第1张\n{\"type\":\"codex\",\"refresh_token\":\"rt.1234567890123\"}"
	records, err := ParseSections(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].Index != 1 || records[1].Index != 2 {
		t.Fatalf("unexpected records: %#v", records)
	}
	redacted := Redact(records[0].Data).(map[string]any)
	if redacted["refresh_token"] != "[REDACTED]" {
		t.Fatalf("refresh token was not redacted: %#v", redacted)
	}
}

func TestParseSingleObject(t *testing.T) {
	records, err := ParseSections("prefix {\"type\":\"codex\",\"email\":\"demo@example.com\"} suffix")
	if err != nil || len(records) != 1 || records[0].Index != 1 {
		t.Fatalf("unexpected result: %#v, %v", records, err)
	}
}

func TestRejectDuplicateSection(t *testing.T) {
	_, err := ParseSections("第1张\n{}\n第1张\n{}")
	if err == nil {
		t.Fatal("expected duplicate section error")
	}
}
