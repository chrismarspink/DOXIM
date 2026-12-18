package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Parser budgets are fixed for this instance. Only a single set of limits is accepted.
func limits68() error {
	f, e := os.Open(filepath.Join(root, "input-limits.json"))
	if e != nil {
		return e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 65537))
	if e != nil || len(b) > 65536 {
		return fmt.Errorf("판독 설정 파일 오류")
	}
	b = bytes.TrimPrefix(b, []byte{239, 187, 191})
	dec := json.NewDecoder(bytes.NewReader(b))
	err := fmt.Errorf("판독 한도 6개 항목을 확인하세요")
	t, e := dec.Token()
	if e != nil || t != json.Delim('{') {
		return err
	}
	seen := map[string]bool{}
	for dec.More() {
		key, e := dec.Token()
		s, ok := key.(string)
		if e != nil || !ok || seen[s] {
			return err
		}
		switch s {
		case "file_mib", "text_mib", "pdf_pages", "ocr_images", "min_short_px", "formats":
		default:
			return err
		}
		var value json.RawMessage
		if dec.Decode(&value) != nil || string(value) == "null" {
			return err
		}
		seen[s] = true
	}
	t, e = dec.Token()
	var l limits
	if e != nil || t != json.Delim('}') || len(seen) != 6 || dec.Decode(new(any)) != io.EOF || json.Unmarshal(b, &l) != nil || !l.valid() {
		return err
	}
	active = l
	return nil
}
