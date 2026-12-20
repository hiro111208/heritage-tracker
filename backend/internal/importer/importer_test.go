package importer

import (
	"strings"
	"testing"
)

func TestParseQuotedFieldsAndAlignedCountries(t *testing.T) {
	csv := `Name (English),Short description (English),Description (English),Justification for inscription (English),Year of inscription,Category,States Parties,States Parties (ISO codes),Transboundary,UUID,ID
"Quoted, Site",Short,Description,Justification,2013,Cultural,Japan,JP,false,aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa,660
Rome,,,,1980,Cultural,"Italy,Holy See","IT,VA",true,bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb,775
`
	records, err := Parse(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("len = %d, want 2", len(records))
	}
	if records[0].Name != "Quoted, Site" {
		t.Fatalf("name = %q", records[0].Name)
	}
	if len(records[1].Countries) != 2 || records[1].Countries[1].Code != "VA" {
		t.Fatalf("countries = %+v", records[1].Countries)
	}
	if records[1].ShortDescription != nil {
		t.Fatal("expected empty short description to be nil")
	}
}

func TestParseRejectsUnknownCategoryAndMisalignedCountries(t *testing.T) {
	badCategory := `Name (English),Short description (English),Description (English),Justification for inscription (English),Year of inscription,Category,States Parties,States Parties (ISO codes),Transboundary,UUID,ID
Site,Short,Description,Justification,2013,Unknown,Japan,JP,false,aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa,1
`
	if _, err := Parse(strings.NewReader(badCategory)); err == nil {
		t.Fatal("expected unknown category to fail")
	}

	misaligned := `Name (English),Short description (English),Description (English),Justification for inscription (English),Year of inscription,Category,States Parties,States Parties (ISO codes),Transboundary,UUID,ID
Rome,Short,Description,Justification,1980,Cultural,"Italy,Holy See",IT,true,aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa,91
`
	if _, err := Parse(strings.NewReader(misaligned)); err == nil {
		t.Fatal("expected misaligned country lists to fail")
	}
}

func TestParseAllowsMissingISOCodes(t *testing.T) {
	csv := `Name (English),Short description (English),Description (English),Justification for inscription (English),Year of inscription,Category,States Parties,States Parties (ISO codes),Transboundary,UUID,ID
Old City of Jerusalem and its Walls,Short,Description,Justification,1981,Cultural,Jerusalem (Site proposed by Jordan),,false,6719d23a-c561-5aef-87ef-6902c2e3d481,148
`
	records, err := Parse(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("len = %d, want 1", len(records))
	}
	if records[0].UNESCOID != 148 {
		t.Fatalf("unesco id = %d", records[0].UNESCOID)
	}
	if len(records[0].Countries) != 0 {
		t.Fatalf("countries = %+v, want none", records[0].Countries)
	}
}
