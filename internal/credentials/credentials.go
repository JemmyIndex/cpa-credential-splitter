package credentials

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
)

type Record struct {
	Index int
	Name  string
	Data  map[string]any
}

var sectionHeader = regexp.MustCompile(`(?m)^\s*第\s*(\d+)\s*张\s*$`)

// ParseSections parses a string containing blocks such as "第1张" followed by
// one JSON object. A single bare JSON object is accepted as well.
func ParseSections(input string) ([]Record, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, errors.New("input is empty")
	}

	matches := sectionHeader.FindAllStringSubmatchIndex(input, -1)
	if len(matches) == 0 {
		value, err := decodeObject(input)
		if err != nil {
			return nil, fmt.Errorf("input is not a JSON object: %w", err)
		}
		return []Record{{Index: 1, Name: "credential-001.json", Data: value}}, nil
	}

	records := make([]Record, 0, len(matches))
	seen := map[int]bool{}
	for i, match := range matches {
		indexStart, indexEnd := match[2], match[3]
		index := 0
		if _, err := fmt.Sscanf(input[indexStart:indexEnd], "%d", &index); err != nil || index < 1 {
			return nil, fmt.Errorf("invalid section number near offset %d", indexStart)
		}
		if seen[index] {
			return nil, fmt.Errorf("duplicate section number %d", index)
		}
		seen[index] = true

		bodyStart := match[1]
		bodyEnd := len(input)
		if i+1 < len(matches) {
			bodyEnd = matches[i+1][0]
		}
		value, err := decodeObject(input[bodyStart:bodyEnd])
		if err != nil {
			return nil, fmt.Errorf("section %d: %w", index, err)
		}
		records = append(records, Record{Index: index, Name: fmt.Sprintf("credential-%03d.json", index), Data: value})
	}
	sort.Slice(records, func(i, j int) bool { return records[i].Index < records[j].Index })
	return records, nil
}

func decodeObject(raw string) (map[string]any, error) {
	raw = strings.TrimSpace(raw)
	start := strings.IndexByte(raw, '{')
	end := strings.LastIndexByte(raw, '}')
	if start < 0 || end < start {
		return nil, errors.New("JSON object not found")
	}
	raw = raw[start : end+1]
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var value map[string]any
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if value == nil {
		return nil, errors.New("JSON value must be an object")
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, errors.New("multiple JSON values in section")
		}
		return nil, fmt.Errorf("invalid trailing JSON: %w", err)
	}
	return value, nil
}

var secretKeys = map[string]struct{}{
	"access_token": {}, "refresh_token": {}, "id_token": {}, "token": {},
	"api_key": {}, "apikey": {}, "authorization": {}, "cookie": {},
	"client_secret": {}, "password": {}, "secret": {},
}

// Redact returns a deep copy with credential material replaced by a marker.
func Redact(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			normalized := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(key), "-", "_"))
			if _, ok := secretKeys[normalized]; ok || strings.HasSuffix(normalized, "_token") {
				out[key] = "[REDACTED]"
				continue
			}
			out[key] = Redact(item)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = Redact(item)
		}
		return out
	case string:
		if looksLikeBearerOrJWT(typed) {
			return "[REDACTED]"
		}
		return typed
	default:
		return value
	}
}

func looksLikeBearerOrJWT(value string) bool {
	trimmed := strings.TrimSpace(value)
	if strings.HasPrefix(strings.ToLower(trimmed), "bearer ") {
		return true
	}
	if strings.HasPrefix(trimmed, "eyJ") && strings.Count(trimmed, ".") >= 2 {
		return true
	}
	return strings.HasPrefix(trimmed, "rt.") && len(trimmed) > 12
}

func MarshalRedacted(record Record) ([]byte, error) {
	redacted := Redact(record.Data)
	return json.MarshalIndent(redacted, "", "  ")
}

func Summary(records []Record) []map[string]any {
	out := make([]map[string]any, 0, len(records))
	for _, record := range records {
		keys := make([]string, 0, len(record.Data))
		for key := range record.Data {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		out = append(out, map[string]any{"index": record.Index, "name": record.Name, "keys": keys})
	}
	return out
}

func IsJSON(value []byte) bool { return json.Valid(bytes.TrimSpace(value)) }
