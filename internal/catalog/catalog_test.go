package catalog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chaosforge/disease-qc-metric-diff/internal/caliber"
)

func loadDict(t *testing.T) *caliber.Dictionary {
	t.Helper()
	d, err := caliber.Load("../../data/caliber_dictionary.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestCatalog_EntriesMatchDictionary(t *testing.T) {
	d := loadDict(t)
	c := Build(d)
	if len(c.Entries) != len(d.Indicators) {
		t.Fatalf("catalog %d != dictionary %d", len(c.Entries), len(d.Indicators))
	}
	for _, e := range c.Entries {
		if e.CaliberVersion == "" || e.SourceRef == "" {
			t.Fatalf("entry missing version/source: %+v", e)
		}
	}
	opts, columns := Options(c)
	if len(opts) != len(c.Entries) || len(columns) != 9 {
		t.Fatalf("options %d columns %d", len(opts), len(columns))
	}
	path := filepath.Join(t.TempDir(), "catalog.json")
	if err := WriteJSON(c, path); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	var check Catalog
	_ = json.Unmarshal(raw, &check)
	if len(check.Entries) != len(c.Entries) {
		t.Fatal("written catalog mismatch")
	}
}

func TestCatalog_Docs_WithSourceRef(t *testing.T) {
	d := loadDict(t)
	markdown := GenerateDocs(d)
	docs, err := ParseDocs(markdown)
	if err != nil || len(docs) != len(d.Indicators) {
		t.Fatalf("docs=%d err=%v", len(docs), err)
	}
	for _, doc := range docs {
		if !strings.Contains(doc.SourceRef, "国卫办医函") {
			t.Fatalf("doc %s missing source: %s", doc.Code, doc.SourceRef)
		}
	}
}

func TestCatalog_Docs_BadParagraph_Errors(t *testing.T) {
	bad := "## `MER-TQ-99` 口径\n\n没有出处的段落\n"
	_, err := ParseDocs(bad)
	if err == nil || !strings.Contains(err.Error(), "出处") {
		t.Fatalf("bad paragraph must error with location: %v", err)
	}
}

func TestCatalog_Corpus_GeneratedDeterministically(t *testing.T) {
	d := loadDict(t)
	opts := CorpusOptions{Depts: 12, Indicators: 24, Periods: 36, Seed: 20260101}
	a, err := GenerateCorpus(d, opts)
	if err != nil || len(a) != 10368 {
		t.Fatalf("rows=%d err=%v", len(a), err)
	}
	b, _ := GenerateCorpus(d, opts)
	rawA, _ := json.Marshal(a)
	rawB, _ := json.Marshal(b)
	if string(rawA) != string(rawB) {
		t.Fatal("fixed seed must produce identical corpus")
	}
	for _, r := range a {
		if r.CaliberVersion == "" || r.IndicatorCode == "" || r.Period == "" {
			t.Fatalf("incomplete row: %+v", r)
		}
	}
	if !RedactCheck(a) {
		t.Fatal("corpus contains patient identifier")
	}
}

func TestCatalog_Corpus_Files(t *testing.T) {
	d := loadDict(t)
	res, err := GenerateFiles(d, CorpusOptions{Depts: 2, Indicators: 3, Periods: 4, Seed: 7}, t.TempDir())
	if err != nil || res.Rows != 24 || len(res.DeptFiles) != 2 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	for _, path := range append(res.DeptFiles, res.System, res.Expected) {
		info, err := os.Stat(path)
		if err != nil || info.Size() == 0 {
			t.Fatalf("missing output %s: %v", path, err)
		}
	}
}
