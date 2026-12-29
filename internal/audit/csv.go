// Package audit provides streaming CSV formatting with formula-injection sanitization.
package audit

import (
	"encoding/csv"
	"io"
	"strings"
)

// UTF8BOM is the byte order mark prepended for Excel Japanese UTF-8 compatibility.
var UTF8BOM = []byte{0xEF, 0xBB, 0xBF}

// EventTypeExportedCSV is recorded whenever an auditor exports the audit trail.
const EventTypeExportedCSV = "audit.exported_csv"

// SanitizeCSVCell neutralizes spreadsheet formula-injection prefixes (=, +, -, @, control
// whitespace, and leading whitespace followed by a formula trigger).
func SanitizeCSVCell(s string) string {
	if s == "" {
		return ""
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r', '\n', '\v', '\f':
		return "'" + s
	}
	trimmed := strings.TrimLeft(s, " \t\r\n\v\f")
	if trimmed != "" {
		switch trimmed[0] {
		case '=', '+', '-', '@':
			return "'" + s
		}
	}
	return s
}

// EventRow represents one exported audit event row.
type EventRow struct {
	PublicID     string
	OccurredAt   string
	ActorKind    string
	ActorID      string
	OnBehalfOfID string
	DepartmentID string
	EventType    string
	EntityType   string
	EntityID     string
	RequestID    string
	MetadataJSON string
}

// WriteCSV streams rows as UTF-8 BOM CSV with formula-injection sanitization.
func WriteCSV(w io.Writer, rows []EventRow) error {
	if _, err := w.Write(UTF8BOM); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	header := []string{
		"public_id",
		"occurred_at",
		"actor_kind",
		"actor_id",
		"on_behalf_of_id",
		"department_id",
		"event_type",
		"entity_type",
		"entity_id",
		"request_id",
		"metadata",
	}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, r := range rows {
		rec := []string{
			SanitizeCSVCell(r.PublicID),
			SanitizeCSVCell(r.OccurredAt),
			SanitizeCSVCell(r.ActorKind),
			SanitizeCSVCell(r.ActorID),
			SanitizeCSVCell(r.OnBehalfOfID),
			SanitizeCSVCell(r.DepartmentID),
			SanitizeCSVCell(r.EventType),
			SanitizeCSVCell(r.EntityType),
			SanitizeCSVCell(r.EntityID),
			SanitizeCSVCell(r.RequestID),
			SanitizeCSVCell(strings.TrimSpace(r.MetadataJSON)),
		}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
