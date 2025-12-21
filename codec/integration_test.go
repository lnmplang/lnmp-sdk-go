package codec

import (
	"testing"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

// Integration tests with real LNMP data

func TestParseLnmpRecord(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantFIDs []core.Fid
	}{
		{
			name:     "Simple record",
			input:    "F12=14532;F7=1",
			wantFIDs: []core.Fid{12, 7},
		},
		{
			name:     "Multiple fields",
			input:    "F1=hello;F2=3.14;F3=true",
			wantFIDs: []core.Fid{1, 2, 3},
		},
		{
			name:     "String with quotes",
			input:    `F5="hello world"`,
			wantFIDs: []core.Fid{5},
		},
		{
			name:     "Array value",
			input:    `F10=[a,b,c]`,
			wantFIDs: []core.Fid{10},
		},
		{
			name:     "Negative integer",
			input:    "F15=-42",
			wantFIDs: []core.Fid{15},
		},
		{
			name:     "Float with negative",
			input:    "F20=-3.14159",
			wantFIDs: []core.Fid{20},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record, err := Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}

			if len(record.Fields) != len(tt.wantFIDs) {
				t.Errorf("Field count = %d, want %d", len(record.Fields), len(tt.wantFIDs))
			}

			for _, fid := range tt.wantFIDs {
				if !record.Has(fid) {
					t.Errorf("Missing FID %d", fid)
				}
			}
		})
	}
}

func TestRoundTripLnmpData(t *testing.T) {
	// Build a record
	record := core.NewRecordBuilder().
		WithInt(12, 14532).
		WithBool(7, true).
		WithString(5, "hello").
		WithFloat(20, 3.14159).
		Build()

	// Encode to text
	encoder := NewEncoder()
	text := encoder.Encode(record)
	t.Logf("Encoded: %s", text)

	// Parse back
	parsed, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Verify fields match
	if len(parsed.Fields) != len(record.Fields) {
		t.Errorf("Field count mismatch: got %d, want %d", len(parsed.Fields), len(record.Fields))
	}

	// Check each field
	for _, field := range record.Fields {
		parsedField := parsed.Get(field.FID)
		if parsedField == nil {
			t.Errorf("Missing FID %d after roundtrip", field.FID)
			continue
		}

		if parsedField.Value.Type != field.Value.Type {
			t.Errorf("FID %d type mismatch: got %v, want %v", field.FID, parsedField.Value.Type, field.Value.Type)
		}
	}
}

func TestBinaryRoundTripWithData(t *testing.T) {
	// Use standard FIDs from core package
	fidUserID := core.Fid(12)
	fidUsername := core.Fid(5)
	fidIsActive := core.Fid(7)
	fidConfidence := core.Fid(20)
	fidRoles := core.Fid(23)

	// Create complex record
	record := core.NewRecordBuilder().
		WithInt(fidUserID, 123456).
		WithString(fidUsername, "test_user").
		WithBool(fidIsActive, true).
		WithFloat(fidConfidence, 0.95).
		WithArray(fidRoles, []string{"admin", "user"}).
		Build()

	// Binary encode
	encoder := NewBinaryEncoder()
	data, err := encoder.Encode(record)
	if err != nil {
		t.Fatalf("Binary encode failed: %v", err)
	}

	t.Logf("Binary size: %d bytes", len(data))

	// Binary decode
	decoder := NewBinaryDecoder()
	decoded, err := decoder.Decode(data)
	if err != nil {
		t.Fatalf("Binary decode failed: %v", err)
	}

	// Verify
	if len(decoded.Fields) != len(record.Fields) {
		t.Errorf("Field count mismatch: got %d, want %d", len(decoded.Fields), len(record.Fields))
	}

	// Check user_id
	if val, ok := decoded.GetValue(fidUserID).AsInt(); ok {
		if val != 123456 {
			t.Errorf("user_id = %d, want 123456", val)
		}
	} else {
		t.Error("Failed to get user_id")
	}

	// Check username
	if val, ok := decoded.GetValue(fidUsername).AsString(); ok {
		if val != "test_user" {
			t.Errorf("username = %s, want test_user", val)
		}
	} else {
		t.Error("Failed to get username")
	}
}

func TestChecksumValidation(t *testing.T) {
	record := core.NewRecordBuilder().
		WithInt(12, 100).
		WithString(5, "test").
		Build()

	// Compute checksum for each field
	for _, field := range record.Fields {
		checksum := core.Compute(field.FID, "", &field.Value)
		t.Logf("FID %d checksum: %08x", field.FID, checksum)

		if checksum == 0 {
			t.Errorf("Checksum for FID %d should not be 0", field.FID)
		}
	}
}

func TestStructuralLimitsValidation(t *testing.T) {
	// Create limits
	limits := &core.StructuralLimits{
		MaxDepth:      2,
		MaxFields:     5,
		MaxStringLen:  100,
		MaxArrayItems: 10,
	}

	// Valid record
	record := core.NewRecordBuilder().
		WithInt(1, 100).
		WithString(2, "short").
		Build()

	if err := limits.ValidateRecord(record); err != nil {
		t.Errorf("Valid record failed: %v", err)
	}

	// Too many fields
	builder := core.NewRecordBuilder()
	for i := 1; i <= 10; i++ {
		builder.WithInt(core.Fid(i), int64(i))
	}
	bigRecord := builder.Build()

	err := limits.ValidateRecord(bigRecord)
	if err == nil {
		t.Error("Should fail with too many fields")
	}
}

func TestProfileConfiguration(t *testing.T) {
	profiles := []core.Profile{
		core.ProfileLoose,
		core.ProfileStandard,
		core.ProfileStrict,
	}

	for _, profile := range profiles {
		config := profile.Config()
		t.Logf("Profile %s: RejectUnsorted=%v, RequireTypeHints=%v",
			profile.String(), config.RejectUnsortedFields, config.RequireTypeHints)

		if profile == core.ProfileStrict {
			if !config.RejectUnsortedFields {
				t.Error("Strict should reject unsorted fields")
			}
		}
	}
}

func TestLexerTokenization(t *testing.T) {
	input := `F12=14532;F7=true;F5="hello world"`

	lexer := NewLexer(input)
	t.Logf("Token count: %d", lexer.TokenCount())

	tokens := lexer.AllTokens()
	for i, tok := range tokens {
		t.Logf("Token %d: Type=%d, Literal=%q", i, tok.Type, tok.Literal)
	}

	// Should have: F12, =, 14532, ;, F7, =, true, ;, F5, =, "hello world"
	if lexer.TokenCount() < 9 {
		t.Errorf("Expected at least 9 tokens, got %d", lexer.TokenCount())
	}
}

func TestEquivalenceMapping(t *testing.T) {
	mapper := NewEquivalenceMapper()
	mapper.ApplyBooleanMappings(7)

	tests := []struct {
		input string
		want  string
	}{
		{"yes", "1"},
		{"Yes", "1"},
		{"true", "1"},
		{"no", "0"},
		{"false", "0"},
	}

	for _, tt := range tests {
		if got, ok := mapper.Map(7, tt.input); ok {
			if got != tt.want {
				t.Errorf("Map(%q) = %q, want %q", tt.input, got, tt.want)
			}
		} else {
			t.Errorf("Map(%q) not found", tt.input)
		}
	}
}

func TestNormalizerFloatPrecision(t *testing.T) {
	config := &NormalizationConfig{
		FloatPrecision:      2,
		RemoveTrailingZeros: true,
	}
	normalizer := NewValueNormalizer(config)

	value := core.NewFloatValue(3.14159)
	normalized := normalizer.Normalize(&value)

	if f, ok := normalized.AsFloat(); ok {
		if f != 3.14 {
			t.Errorf("Normalized = %f, want 3.14", f)
		}
	}
}

func TestContainerHeader(t *testing.T) {
	// Create header
	header := core.NewContainerHeader(core.ModeBinary)
	header.SetFlag(core.FlagChecksumRequired)

	// Encode
	data := header.Encode()
	t.Logf("Header size: %d bytes", len(data))

	if len(data) != core.HeaderSize {
		t.Errorf("Header size = %d, want %d", len(data), core.HeaderSize)
	}

	// Parse back
	parsed, err := core.ParseHeader(data)
	if err != nil {
		t.Fatalf("ParseHeader failed: %v", err)
	}

	if parsed.Mode != core.ModeBinary {
		t.Errorf("Mode = %v, want Binary", parsed.Mode)
	}

	if !parsed.HasFlag(core.FlagChecksumRequired) {
		t.Error("Should have checksum flag")
	}
}
