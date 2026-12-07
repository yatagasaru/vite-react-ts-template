package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// inlineSnapshotSrc mirrors a PB-generated snapshot with the JSON inlined as a
// raw string; backticks inside the SQL index string are escaped with
// backtickEscape.
var inlineSnapshotSrc = strings.Join([]string{
	"package dev_migrations",
	"",
	"import (",
	"m \"ganigeorgiev.com/pocketbase/pocketbase/migrations\"",
	")",
	"",
	"func init() {",
	"\tjsonData := `",
	"[",
	"  {",
	"    \"name\": \"posts\",",
	"    \"indexes\": [",
	"      \"CREATE INDEX ` + \"`\" + `idx_posts` + \"`\" + ` ON ` + \"`\" + `posts` + \"`\" + ` (` + \"`\" + `id` + \"`\" + `)\"",
	"    ],",
	"    \"fields\": [",
	"      {\"name\": \"id\", \"type\": \"text\", \"max\": 15}",
	"    ]",
	"  }",
	"]`",
	"\tapp.ImportCollectionsByMarshaledJSON([]byte(jsonData), false)",
	"}",
}, "\n")

// inlineSnapshotSameSchema is inlineSnapshotSrc with reordered keys and an
// extra empty "help": a different file, the same schema after normalization.
var inlineSnapshotSameSchema = strings.Join([]string{
	"package dev_migrations",
	"",
	"func init() {",
	"\tjsonData := `",
	"[",
	"  {",
	"    \"fields\": [",
	"      {\"help\": \"\", \"type\": \"text\", \"max\": 15, \"name\": \"id\"}",
	"    ],",
	"    \"indexes\": [",
	"      \"CREATE INDEX ` + \"`\" + `idx_posts` + \"`\" + ` ON ` + \"`\" + `posts` + \"`\" + ` (` + \"`\" + `id` + \"`\" + `)\"",
	"    ],",
	"    \"name\": \"posts\"",
	"  }",
	"]`",
	"}",
}, "\n")

func TestExtractInlineJSON(t *testing.T) {
	got, err := extractInlineJSON(inlineSnapshotSrc)
	if err != nil {
		t.Fatalf("extractInlineJSON: %v", err)
	}

	var doc []map[string]any
	if err := json.Unmarshal(got, &doc); err != nil {
		t.Fatalf("extracted JSON does not parse: %v\n%s", err, got)
	}
	if len(doc) != 1 || doc[0]["name"] != "posts" {
		t.Fatalf("unexpected document: %s", got)
	}

	indexes := doc[0]["indexes"].([]any)
	want := "CREATE INDEX `idx_posts` ON `posts` (`id`)"
	if indexes[0].(string) != want {
		t.Fatalf("backtick escaping not undone:\n got: %s\nwant: %s", indexes[0], want)
	}
}

func TestExtractInlineJSONErrors(t *testing.T) {
	if _, err := extractInlineJSON("package migrations\n// neither marker nor JSON\n"); err == nil {
		t.Fatal("expected an error for a file without a JSON marker")
	}
	if _, err := extractInlineJSON("func init() {\n\tjsonData := `\n[\n"); err == nil {
		t.Fatal("expected an error for an unterminated JSON body")
	}
}

func TestExtractCollectionsJSONEmbed(t *testing.T) {
	dir := t.TempDir()
	want := []byte(`[{"name":"posts"}]`)
	goFile := filepath.Join(dir, "1700000001_collections_snapshot.go")
	jsonFile := filepath.Join(dir, "1700000001_collections_snapshot.json")
	if err := os.WriteFile(goFile, []byte("//go:embed 1700000001_collections_snapshot.json\nvar collectionsSnapshot []byte\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jsonFile, want, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := extractCollectionsJSON(goFile)
	if err != nil {
		t.Fatalf("extractCollectionsJSON: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestExtractCollectionsJSONInline(t *testing.T) {
	dir := t.TempDir()
	goFile := filepath.Join(dir, "9_collections_snapshot.go")
	if err := os.WriteFile(goFile, []byte(inlineSnapshotSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := extractCollectionsJSON(goFile); err != nil {
		t.Fatalf("extractCollectionsJSON: %v", err)
	}
}

func TestNormalizeSerializerDriftComparesEqual(t *testing.T) {
	// help "" vs omitted, null vs [], "" vs null: serializer-era cosmetics only.
	newer := []byte(`[
  {"name": "posts", "listRule": "", "exceptDomains": null,
   "fields": [{"name": "title", "type": "text", "help": "", "presentable": false}]}
]`)
	older := []byte(`[
  {"name": "posts", "listRule": null, "exceptDomains": [],
   "fields": [{"name": "title", "type": "text", "presentable": false}]}
]`)

	aJSON, bJSON := mustMarshal(t, mustCanonical(t, newer)), mustMarshal(t, mustCanonical(t, older))
	if !bytes.Equal(aJSON, bJSON) {
		t.Fatalf("cosmetic-only difference compares unequal:\n%s\n%s", aJSON, bJSON)
	}
}

func TestRealDifferenceComparesUnequal(t *testing.T) {
	template := `[
  {"name": "posts", "fields": [
    {"name": "id", "type": "text", "max": %d}
  ]}
]`
	aJSON := mustMarshal(t, mustCanonical(t, []byte(fmt.Sprintf(template, 15))))
	bJSON := mustMarshal(t, mustCanonical(t, []byte(fmt.Sprintf(template, 20))))
	if bytes.Equal(aJSON, bJSON) {
		t.Fatal("a real field change compares equal")
	}
}

func TestRunExitCodes(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	committed := write("1700000001_collections_snapshot.go", inlineSnapshotSrc)
	freshSameSchema := write("17_collections_snapshot.go", inlineSnapshotSameSchema)
	freshChangedSchema := write("18_collections_snapshot.go",
		strings.Replace(inlineSnapshotSameSchema, `"max": 15`, `"max": 20`, 1))

	var stdout, stderr bytes.Buffer

	if code := run([]string{freshSameSchema, committed}, &stdout, &stderr); code != 0 {
		t.Fatalf("identical schemas: exit %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "identical") {
		t.Fatalf("identical schemas: unexpected stdout: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{freshChangedSchema, committed}, &stdout, &stderr); code != 1 {
		t.Fatalf("changed schema: exit %d, stderr: %s", code, stderr.String())
	}
	if out := stdout.String(); !strings.Contains(out, "differ") || !strings.Contains(out, "posts") {
		t.Fatalf("changed schema: unexpected stdout: %s", out)
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{filepath.Join(dir, "missing.go"), committed}, &stdout, &stderr); code != 2 {
		t.Fatalf("missing file: exit %d, stdout: %s", code, stdout.String())
	}
	if stderr.String() == "" {
		t.Fatal("missing file: error not reported on stderr")
	}

	stderr.Reset()
	if code := run([]string{committed}, &stdout, &stderr); code != 2 {
		t.Fatalf("bad usage: exit %d", code)
	}

	// Malformed JSON must fail closed (exit 2), never read as "differ"
	// (exit 1), which would promote on a corrupt snapshot.
	stdout.Reset()
	stderr.Reset()
	freshBroken := write("19_collections_snapshot.go",
		"package dev_migrations\n\nfunc init() {\n\tjsonData := `[not json]`\n\tapp.ImportCollectionsByMarshaledJSON([]byte(jsonData), false)\n}\n")
	if code := run([]string{freshBroken, committed}, &stdout, &stderr); code != 2 {
		t.Fatalf("malformed JSON: exit %d, stdout: %s, stderr: %s", code, stdout.String(), stderr.String())
	}
	if stderr.String() == "" {
		t.Fatal("malformed JSON: error not reported on stderr")
	}
}

func mustCanonical(t *testing.T, raw []byte) any {
	t.Helper()
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parsing test JSON: %v", err)
	}
	return normalize(doc)
}

func mustMarshal(t *testing.T, doc any) []byte {
	t.Helper()
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshaling test JSON: %v", err)
	}
	return b
}
