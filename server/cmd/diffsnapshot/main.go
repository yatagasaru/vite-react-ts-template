// Command diffsnapshot semantically compares two PocketBase collections
// snapshots so db:generate can abort as a clean no-op when the dev DB schema
// has not changed since the last promoted snapshot.
//
// Both snapshot shapes are supported: "//go:embed <name>.json" (JSON in a
// sibling file) and "jsonData := `...`" (JSON inlined, with literal backticks
// escaped as ` + "`" + `).
//
// The comparison is semantic, not byte-level: serializer-era cosmetics (empty
// "help" keys, null vs [] on unset lists, "" vs omitted values) are normalized
// away so only real schema changes compare unequal.
//
// Exit codes: 0 = semantically identical, 1 = differ, 2 = read/parse error.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run compares the two snapshot files and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		_, _ = fmt.Fprintf(stderr, "usage: diffsnapshot <snapshotA.go> <snapshotB.go>\n")
		return 2
	}

	docs := make([]any, 2)
	canonical := make([][]byte, 2)
	for i, path := range args {
		doc, err := canonicalSnapshot(path)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "diffsnapshot: %v\n", err)
			return 2
		}
		canonical[i], err = json.Marshal(doc)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "diffsnapshot: canonicalizing %s: %v\n", path, err)
			return 2
		}
		docs[i] = doc
	}

	if bytes.Equal(canonical[0], canonical[1]) {
		_, _ = fmt.Fprintln(stdout, "diffsnapshot: snapshots are semantically identical")
		return 0
	}

	_, _ = fmt.Fprintf(stdout, "diffsnapshot: snapshots differ (%s)\n", diffHint(docs[0], docs[1]))
	return 1
}

// canonicalSnapshot loads a snapshot file, extracts its collections JSON and
// returns the normalized document.
func canonicalSnapshot(path string) (any, error) {
	raw, err := extractCollectionsJSON(path)
	if err != nil {
		return nil, err
	}
	var doc any
	// UseNumber: float64 would round integers above 2^53 and could mask real
	// differences.
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("%s: parsing collections JSON: %w", path, err)
	}
	return normalize(doc), nil
}

// embedJSONRe matches the //go:embed directive of snapshots whose JSON lives
// in a sibling .json file.
var embedJSONRe = regexp.MustCompile(`(?m)^//go:embed\s+(\S+\.json)\s*$`)

// extractCollectionsJSON returns the raw collections JSON held by a generated
// snapshot .go file.
func extractCollectionsJSON(path string) ([]byte, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if m := embedJSONRe.FindSubmatch(src); m != nil {
		companion := filepath.Join(filepath.Dir(path), string(m[1]))
		companionJSON, err := os.ReadFile(companion)
		if err != nil {
			return nil, fmt.Errorf("%s: reading embedded %s: %w", path, companion, err)
		}
		return companionJSON, nil
	}
	return extractInlineJSON(string(src))
}

// inlineJSONMarker starts the raw string the generator inlines snapshot JSON
// into.
const inlineJSONMarker = "jsonData := `"

// backtickEscape is how a literal backtick inside the inlined JSON is encoded
// in the generated Go source.
const backtickEscape = "` + \"`\" + `"

// extractInlineJSON pulls the JSON out of a backtick-inlined snapshot, undoing
// the backtick escapes.
func extractInlineJSON(src string) ([]byte, error) {
	var buf strings.Builder
	foundMarker, closed := false, false
scan:
	for _, line := range strings.Split(src, "\n") {
		segment := line
		if !foundMarker {
			idx := strings.Index(line, inlineJSONMarker)
			if idx < 0 {
				continue // still before the JSON body
			}
			foundMarker = true
			segment = line[idx+len(inlineJSONMarker):]
		}
		trimmed := strings.TrimRight(segment, " \t\r")
		if strings.HasSuffix(trimmed, "]`") {
			buf.WriteString(trimmed[:len(trimmed)-1])
			closed = true
			break scan
		}
		buf.WriteString(segment)
		buf.WriteString("\n")
	}
	if !foundMarker {
		return nil, fmt.Errorf("no collections JSON found: neither a //go:embed <name>.json directive nor a %q marker", inlineJSONMarker)
	}
	if !closed {
		return nil, fmt.Errorf("unterminated collections JSON: no line ends with ]`")
	}
	return []byte(strings.ReplaceAll(buf.String(), backtickEscape, "`")), nil
}

// normalize strips serializer-era cosmetics: keys whose value is null, an
// empty array or an empty string, plus the "help" key entirely.
func normalize(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if k == "help" || isEmptyValue(val) {
				continue
			}
			out[k] = normalize(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, item := range t {
			out[i] = normalize(item)
		}
		return out
	default:
		return v
	}
}

// isEmptyValue reports whether v is one of the three "unset" spellings the
// serializers swap between: null, "" and [].
func isEmptyValue(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return t == ""
	case []any:
		return len(t) == 0
	default:
		return false
	}
}

// diffHint summarizes in one line which collections differ.
func diffHint(docA, docB any) string {
	aNames, bNames := nameIndex(docA), nameIndex(docB)

	var onlyA, onlyB, changed []string
	for _, name := range sortedNames(aNames, bNames) {
		switch {
		case aNames[name] == nil:
			onlyB = append(onlyB, name)
		case bNames[name] == nil:
			onlyA = append(onlyA, name)
		case !bytes.Equal(aNames[name], bNames[name]):
			changed = append(changed, name)
		}
	}

	var parts []string
	if len(onlyA) > 0 {
		parts = append(parts, fmt.Sprintf("only in the first: %s", strings.Join(onlyA, ", ")))
	}
	if len(onlyB) > 0 {
		parts = append(parts, fmt.Sprintf("only in the second: %s", strings.Join(onlyB, ", ")))
	}
	if len(changed) > 0 {
		parts = append(parts, fmt.Sprintf("changed: %s", strings.Join(changed, ", ")))
	}
	if len(parts) == 0 {
		return "difference outside the named collections"
	}
	return strings.Join(parts, "; ")
}

// nameIndex canonicalizes each top-level collection object keyed by its name.
func nameIndex(doc any) map[string][]byte {
	out := map[string][]byte{}
	arr, ok := doc.([]any)
	if !ok {
		return out
	}
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		if name == "" {
			continue
		}
		if b, err := json.Marshal(m); err == nil {
			out[name] = b
		}
	}
	return out
}

// sortedNames returns the sorted union of both name indexes.
func sortedNames(a, b map[string][]byte) []string {
	seen := map[string]bool{}
	names := make([]string, 0, len(a)+len(b))
	for _, m := range []map[string][]byte{a, b} {
		for name := range m {
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	return names
}
