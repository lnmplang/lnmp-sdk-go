// Package envelope - Text codec (matches text_codec.rs)
package envelope

import (
	"fmt"
	"strings"

	"github.com/lnmplang/lnmp-sdk-go/codec"
)

// TextEncoder encodes envelopes to text format
type TextEncoder struct{}

// NewTextEncoder creates text encoder
func NewTextEncoder() *TextEncoder {
	return &TextEncoder{}
}

// Encode encodes envelope to LNMP text format with headers
func (e *TextEncoder) Encode(env *Envelope) string {
	var sb strings.Builder

	// Header section
	sb.WriteString("# LNMP Envelope\n")
	if env.Source != "" {
		sb.WriteString(fmt.Sprintf("# Source: %s\n", env.Source))
	}
	if env.TraceID != "" {
		sb.WriteString(fmt.Sprintf("# TraceID: %s\n", env.TraceID))
	}
	if env.SpanID != "" {
		sb.WriteString(fmt.Sprintf("# SpanID: %s\n", env.SpanID))
	}
	if env.Version != "" {
		sb.WriteString(fmt.Sprintf("# Version: %s\n", env.Version))
	}
	if len(env.Labels) > 0 {
		sb.WriteString("# Labels: ")
		first := true
		for k, v := range env.Labels {
			if !first {
				sb.WriteString(",")
			}
			sb.WriteString(fmt.Sprintf("%s=%s", k, v))
			first = false
		}
		sb.WriteString("\n")
	}
	sb.WriteString("\n")

	// Record section
	if env.Record != nil {
		encoder := codec.NewEncoder()
		sb.WriteString(encoder.Encode(env.Record))
	}

	return sb.String()
}

// TextDecoder decodes envelopes from text format
type TextDecoder struct{}

// NewTextDecoder creates text decoder
func NewTextDecoder() *TextDecoder {
	return &TextDecoder{}
}

// Decode decodes envelope from LNMP text format
func (d *TextDecoder) Decode(text string) (*Envelope, error) {
	env := &Envelope{
		Labels: make(map[string]string),
	}

	lines := strings.Split(text, "\n")
	var recordLines []string
	inRecord := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "#") {
			// Header line
			headerContent := strings.TrimPrefix(line, "#")
			headerContent = strings.TrimSpace(headerContent)

			if strings.HasPrefix(headerContent, "Source:") {
				env.Source = strings.TrimSpace(strings.TrimPrefix(headerContent, "Source:"))
			} else if strings.HasPrefix(headerContent, "TraceID:") {
				env.TraceID = strings.TrimSpace(strings.TrimPrefix(headerContent, "TraceID:"))
			} else if strings.HasPrefix(headerContent, "SpanID:") {
				env.SpanID = strings.TrimSpace(strings.TrimPrefix(headerContent, "SpanID:"))
			} else if strings.HasPrefix(headerContent, "Version:") {
				env.Version = strings.TrimSpace(strings.TrimPrefix(headerContent, "Version:"))
			} else if strings.HasPrefix(headerContent, "Labels:") {
				labelsStr := strings.TrimSpace(strings.TrimPrefix(headerContent, "Labels:"))
				for _, pair := range strings.Split(labelsStr, ",") {
					parts := strings.SplitN(pair, "=", 2)
					if len(parts) == 2 {
						env.Labels[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
					}
				}
			}
		} else if line != "" {
			inRecord = true
			recordLines = append(recordLines, line)
		} else if inRecord {
			break
		}
	}

	// Parse record
	if len(recordLines) > 0 {
		recordText := strings.Join(recordLines, "\n")
		record, err := codec.Parse(recordText)
		if err != nil {
			return nil, err
		}
		env.Record = record
	}

	return env, nil
}

// FormatEnvelope formats envelope for display
func FormatEnvelope(env *Envelope) string {
	var sb strings.Builder

	sb.WriteString("╔══════════════════════════════════════╗\n")
	sb.WriteString("║           LNMP Envelope              ║\n")
	sb.WriteString("╠══════════════════════════════════════╣\n")

	if env.Source != "" {
		sb.WriteString(fmt.Sprintf("║ Source:  %-28s║\n", env.Source))
	}
	if env.TraceID != "" {
		sb.WriteString(fmt.Sprintf("║ TraceID: %-28s║\n", truncate(env.TraceID, 28)))
	}
	if env.SpanID != "" {
		sb.WriteString(fmt.Sprintf("║ SpanID:  %-28s║\n", truncate(env.SpanID, 28)))
	}
	if env.Version != "" {
		sb.WriteString(fmt.Sprintf("║ Version: %-28s║\n", env.Version))
	}

	if len(env.Labels) > 0 {
		sb.WriteString("╠══════════════════════════════════════╣\n")
		sb.WriteString("║ Labels:                              ║\n")
		for k, v := range env.Labels {
			sb.WriteString(fmt.Sprintf("║   %s: %-25s║\n", k, truncate(v, 25)))
		}
	}

	if env.Record != nil {
		sb.WriteString("╠══════════════════════════════════════╣\n")
		sb.WriteString(fmt.Sprintf("║ Record: %-29s║\n", fmt.Sprintf("%d fields", len(env.Record.Fields))))
	}

	sb.WriteString("╚══════════════════════════════════════╝\n")

	return sb.String()
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
