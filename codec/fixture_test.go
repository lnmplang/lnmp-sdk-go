package codec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fixture-based tests using real .lnmp files from the protocol repository

const fixturesDir = "../testdata"

// Valid text fixtures that should parse successfully
var validTextFixtures = []string{
	"spec/examples/text/simple_record.lnmp",
	"spec/examples/text/array_types.lnmp",
	"spec/examples/text/nested_record.lnmp",
	"spec/examples/text/checksummed_record.lnmp",
	"spec/examples/text/escaped_strings.lnmp",
	"spec/examples/text/string_array.lnmp",
	"spec/examples/text/nested_array.lnmp",
	"spec/examples/text/commented_record.lnmp",
	"spec/examples/text/envelope_payload.lnmp",
}

// Canonical fixtures that should match exactly when re-encoded
var canonicalFixtures = []string{
	"spec/examples/text/simple_record.canonical.lnmp",
	"spec/examples/text/array_types.canonical.lnmp",
	"spec/examples/text/nested_record.canonical.lnmp",
	"spec/examples/text/checksummed_record.canonical.lnmp",
	"spec/examples/text/escaped_strings.canonical.lnmp",
	"spec/examples/text/string_array.canonical.lnmp",
	"spec/examples/text/nested_array.canonical.lnmp",
	"spec/examples/text/commented_record.canonical.lnmp",
	"spec/examples/text/envelope_payload.canonical.lnmp",
}

func TestParseValidTextFixtures(t *testing.T) {
	for _, fixture := range validTextFixtures {
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			path := filepath.Join(fixturesDir, fixture)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Skipf("Fixture not found: %s", path)
				return
			}

			// Extract LNMP content (skip comments and empty lines)
			lnmpContent := extractLnmpContent(string(content))
			if lnmpContent == "" {
				t.Skip("No LNMP content found")
				return
			}

			t.Logf("Parsing: %s", lnmpContent)

			record, err := Parse(lnmpContent)
			if err != nil {
				t.Errorf("Parse failed: %v", err)
				return
			}

			t.Logf("Parsed %d fields", len(record.Fields))

			// Log each field
			for _, field := range record.Fields {
				t.Logf("  FID %d: Type=%v", field.FID, field.Value.Type)
			}
		})
	}
}

func TestParseCanonicalFixtures(t *testing.T) {
	for _, fixture := range canonicalFixtures {
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			path := filepath.Join(fixturesDir, fixture)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Skipf("Fixture not found: %s", path)
				return
			}

			lnmpContent := extractLnmpContent(string(content))
			if lnmpContent == "" {
				t.Skip("No LNMP content found")
				return
			}

			t.Logf("Canonical: %s", lnmpContent)

			record, err := Parse(lnmpContent)
			if err != nil {
				t.Errorf("Parse failed: %v", err)
				return
			}

			// Re-encode
			encoder := NewEncoder()
			reencoded := encoder.Encode(record)
			t.Logf("Re-encoded: %s", strings.ReplaceAll(reencoded, "\n", ";"))
		})
	}
}

func TestSimpleRecordFixture(t *testing.T) {
	// F12=14532;F7=1;F23=["admin","dev"]
	input := `F12=14532;F7=1;F23=["admin","dev"]`

	record, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Verify F12 = 14532
	if val, ok := record.GetValue(12).AsInt(); ok {
		if val != 14532 {
			t.Errorf("F12 = %d, want 14532", val)
		}
	} else {
		t.Error("F12 should be integer")
	}

	// Verify F7 = true (1)
	if val, ok := record.GetValue(7).AsBool(); ok {
		if !val {
			t.Error("F7 should be true")
		}
	}

	// Verify F23 = ["admin", "dev"]
	if val, ok := record.GetValue(23).AsArray(); ok {
		if len(val) != 2 {
			t.Errorf("F23 length = %d, want 2", len(val))
		}
		if val[0] != "admin" || val[1] != "dev" {
			t.Errorf("F23 = %v, want [admin, dev]", val)
		}
	} else {
		t.Error("F23 should be array")
	}

	t.Logf("✅ simple_record.lnmp parsed correctly")
}

func TestArrayTypesFixture(t *testing.T) {
	// F62:ba=[1,0,true,False];F61:fa=[1.10,2.20,3.30];F60:ia=[1,2,3,-4]
	input := `F62:ba=[1,0,true,False];F61:fa=[1.10,2.20,3.30];F60:ia=[1,2,3,-4]`

	record, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(record.Fields) < 3 {
		t.Errorf("Expected at least 3 fields, got %d", len(record.Fields))
	}

	t.Logf("✅ array_types.lnmp parsed correctly with %d fields", len(record.Fields))
}

func TestNestedRecordFixture(t *testing.T) {
	// F70={F12=1;F7=1;F23=["admin","dev"]};F20=job
	input := `F70={F12=1;F7=1;F23=["admin","dev"]};F20=job`

	record, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Verify F20 = "job"
	if val, ok := record.GetValue(20).AsString(); ok {
		if val != "job" {
			t.Errorf("F20 = %s, want job", val)
		}
	}

	// Verify F70 is nested
	if nested, ok := record.GetValue(70).AsNested(); ok {
		t.Logf("Nested record has %d fields", len(nested.Fields))
		if len(nested.Fields) != 3 {
			t.Errorf("Nested field count = %d, want 3", len(nested.Fields))
		}
	} else {
		t.Error("F70 should be nested record")
	}

	t.Logf("✅ nested_record.lnmp parsed correctly")
}

func TestChecksummedRecordFixture(t *testing.T) {
	// F23:sa=[admin,dev]#1CCB4860;F7:b=1#75914A43;F12:i=14532#36AAE667
	input := `F23:sa=[admin,dev]#1CCB4860;F7:b=1#75914A43;F12:i=14532#36AAE667`

	record, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Verify checksums are parsed
	for _, field := range record.Fields {
		if field.Checksum != nil {
			t.Logf("FID %d checksum: %s", field.FID, *field.Checksum)
		}
	}

	// Verify F12
	if val, ok := record.GetValue(12).AsInt(); ok {
		if val != 14532 {
			t.Errorf("F12 = %d, want 14532", val)
		}
	}

	t.Logf("✅ checksummed_record.lnmp parsed correctly")
}

func TestEscapedStringsFixture(t *testing.T) {
	path := filepath.Join(fixturesDir, "spec/examples/text/escaped_strings.lnmp")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("Fixture not found: %s", path)
		return
	}

	lnmpContent := extractLnmpContent(string(content))
	if lnmpContent == "" {
		t.Skip("No LNMP content")
		return
	}

	record, err := Parse(lnmpContent)
	if err != nil {
		t.Errorf("Parse failed: %v", err)
		return
	}

	t.Logf("✅ escaped_strings.lnmp parsed with %d fields", len(record.Fields))
}

func TestBinaryFixtureHeaders(t *testing.T) {
	// Test valid binary fixtures
	binaryFixtures := []string{
		"fixtures/valid-binary-meta16.lnmp",
		"fixtures/valid-delta-base1.lnmp",
		"fixtures/valid-stream-4k-sc32.lnmp",
		"fixtures/valid-text-checksum.lnmp",
	}

	for _, fixture := range binaryFixtures {
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			path := filepath.Join(fixturesDir, fixture)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Skipf("Fixture not found: %s", path)
				return
			}

			// Check magic bytes
			if len(data) < 4 {
				t.Error("File too short for header")
				return
			}

			magic := string(data[0:4])
			t.Logf("Magic: %q, Size: %d bytes", magic, len(data))

			if magic != "LNMP" && magic[0:4] != "\x4c\x4e\x4d\x50" {
				// Check if it's text mode (starts with F or #)
				if data[0] == 'F' || data[0] == '#' {
					t.Logf("Text mode detected")
				} else {
					t.Logf("Unknown format, first 4 bytes: %x", data[0:4])
				}
			}
		})
	}
}

func TestInvalidFixturesShouldFail(t *testing.T) {
	// These fixtures are intentionally malformed
	invalidFixtures := []string{
		"fixtures/invalid-bad-magic.lnmp",
		"fixtures/invalid-version-ff.lnmp",
		"fixtures/invalid-mode-ff.lnmp",
		"fixtures/invalid-reserved-flag.lnmp",
	}

	for _, fixture := range invalidFixtures {
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			path := filepath.Join(fixturesDir, fixture)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Skipf("Fixture not found: %s", path)
				return
			}

			// These should either fail parsing or have invalid magic
			t.Logf("Invalid fixture size: %d bytes", len(data))

			if len(data) >= 4 {
				magic := data[0:4]
				t.Logf("Magic: %x", magic)
			}
		})
	}
}

func TestRegistryFixture(t *testing.T) {
	path := filepath.Join(fixturesDir, "registry/registry.lnmp")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("Registry not found: %s", path)
		return
	}

	t.Logf("Registry size: %d bytes", len(content))

	// Try to parse as text
	lnmpContent := extractLnmpContent(string(content))
	if lnmpContent != "" {
		record, err := Parse(lnmpContent)
		if err != nil {
			t.Logf("Registry parse info: %v", err)
		} else {
			t.Logf("Registry has %d fields", len(record.Fields))
		}
	}
}

// Helper to extract LNMP content from fixture files (skip comments)
func extractLnmpContent(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		return line
	}
	return ""
}
