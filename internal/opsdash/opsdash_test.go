package opsdash

import (
	"errors"
	"testing"
	"testing/fstest"
)

func TestDocsReader_RejectsTraversalAndUnknownLang(t *testing.T) {
	t.Parallel()
	mem := fstest.MapFS{
		"en/architecture/overview.md": {Data: []byte("# Overview")},
		"jp/architecture/overview.md": {Data: []byte("# 概要")},
		"en/secret.txt":               {Data: []byte("nope")},
	}
	reader := NewDocsReader(mem)

	bad := []struct {
		lang string
		rel  string
	}{
		{"fr", "architecture/overview.md"},
		{"en", "../secret.txt"},
		{"en", "%2e%2e/secret.txt"},
		{"en", "/etc/passwd"},
		{"en", `architecture\overview.md`},
		{"en", "secret.txt"},
		{"en", ""},
	}
	for _, tc := range bad {
		if _, err := reader.ReadDoc(tc.lang, tc.rel); !errors.Is(err, ErrInvalidPath) {
			t.Fatalf("ReadDoc(%q, %q) = %v, want ErrInvalidPath", tc.lang, tc.rel, err)
		}
	}

	got, err := reader.ReadDoc("jp", "architecture/overview.md")
	if err != nil || string(got) != "# 概要" {
		t.Fatalf("ReadDoc(jp) = (%q, %v), want (# 概要, nil)", string(got), err)
	}

	list, err := reader.ListDocs("en")
	if err != nil || len(list) != 1 || list[0].Path != "architecture/overview.md" {
		t.Fatalf("ListDocs(en) = (%v, %v)", list, err)
	}
}
