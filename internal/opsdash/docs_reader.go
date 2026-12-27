// Package opsdash provides embedded design-doc browsing and operational dashboard types.
package opsdash

import (
	"errors"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strings"
)

// Domain errors for ops dashboard and embedded docs reader.
var (
	ErrInvalidPath = errors.New("invalid document path")
	ErrNotFound    = errors.New("document not found")
)

// AllowedLangs lists valid embedded design-doc language folders.
var AllowedLangs = []string{"en", "jp"}

// DocEntry represents a single markdown document in the embedded docs FS.
type DocEntry struct {
	Lang string
	Path string
}

// OpsSummary holds aggregated operational dashboard health metrics.
type OpsSummary struct {
	InReviewRequests          int64
	StaleSteps                int64
	DepartmentsMissingLeaders int64
	ActiveUsers               int64
	AuditEventCount           int64
}

// AuditEvent represents a single read-only audit_events row.
type AuditEvent struct {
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

// AuditEventPage holds a paginated slice of audit events.
type AuditEventPage struct {
	Events []AuditEvent
	Total  int64
	Limit  int
	Offset int
}

// DocsReader reads markdown files safely from an embedded fs.FS.
type DocsReader struct {
	fsys fs.FS
}

// NewDocsReader constructs a DocsReader backed by fsys.
func NewDocsReader(fsys fs.FS) *DocsReader {
	return &DocsReader{fsys: fsys}
}

// ListDocs returns all markdown paths for lang (en or jp).
func (r *DocsReader) ListDocs(lang string) ([]DocEntry, error) {
	if !slices.Contains(AllowedLangs, lang) {
		return nil, ErrInvalidPath
	}
	var out []DocEntry
	err := fs.WalkDir(r.fsys, lang, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		rel := strings.TrimPrefix(p, lang+"/")
		out = append(out, DocEntry{Lang: lang, Path: rel})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ReadDoc reads a single markdown file safely, rejecting traversal attempts and unknown langs.
func (r *DocsReader) ReadDoc(lang, relPath string) ([]byte, error) {
	if !slices.Contains(AllowedLangs, lang) {
		return nil, ErrInvalidPath
	}
	decoded, err := url.PathUnescape(relPath)
	if err != nil {
		return nil, ErrInvalidPath
	}
	if decoded == "" || strings.Contains(decoded, "\x00") || strings.Contains(decoded, "\\") {
		return nil, ErrInvalidPath
	}
	if strings.HasPrefix(decoded, "/") || strings.Contains(decoded, "..") {
		return nil, ErrInvalidPath
	}
	cleaned := path.Clean(decoded)
	if cleaned == "." || strings.HasPrefix(cleaned, "..") || !strings.HasSuffix(cleaned, ".md") {
		return nil, ErrInvalidPath
	}
	full := lang + "/" + cleaned
	data, err := fs.ReadFile(r.fsys, full)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return data, nil
}
