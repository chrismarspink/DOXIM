// Package coverage captures which source components were inspected, in
// original order. The receipt contains no source text, names or identifiers.
package coverage

// States is indexed in ZIP directory order, PDF page order, or text page order.
// R=read, N=verified structural item, U=unsupported, F=failed, -=not reached.
// Independently verify ranges before trusting the scan completion flag.
type Inventory struct {
	Expected    int    `json:"expected"`
	States      string `json:"states"`
	Primary     int    `json:"primary_bytes"`
	BOM         int    `json:"bom_bytes,omitempty"`
	Decoded     int    `json:"added_bytes,omitempty"`
	Attachments int    `json:"pdf_attachments,omitempty"`
	Annotations int    `json:"pdf_annotations,omitempty"`
	Pictures    int    `json:"pictures,omitempty"`
	Renders     int    `json:"page_renders,omitempty"`
	Forms       int    `json:"pdf_forms,omitempty"`
}

type Totals struct {
	Format     string    `json:"format"`
	Input      int       `json:"input_bytes"`
	Units      int       `json:"units"`
	Read       int       `json:"read_units"`
	Entries    int       `json:"archive_entries,omitempty"`
	Opened     int       `json:"opened_entries,omitempty"`
	NonContent int       `json:"non_content_entries,omitempty"`
	Pages      int       `json:"pdf_pages,omitempty"`
	Attempts   int       `json:"pdf_pages_attempted,omitempty"`
	Added      int       `json:"extra_decoded_bytes,omitempty"`
	Inventory  Inventory `json:"inventory"`
}

func (t Totals) Valid(text, ocr int) bool {
	m := t.Inventory
	if m.Expected <= 0 || m.Expected > 50001 || len(m.States) != m.Expected || t.Input <= 0 || t.Units <= 0 || t.Units != t.Read || m.Primary <= 0 ||
		m.Decoded < 0 || m.Decoded > text || m.Primary != text-m.Decoded || m.Decoded != t.Added || m.Attachments != 0 || m.Annotations != 0 ||
		m.Pictures < 0 || m.Renders < 0 || m.Pictures > ocr || m.Renders != ocr-m.Pictures || m.Forms < 0 || m.Forms > 0 && m.Renders == 0 ||
		m.BOM != 0 && m.BOM != 3 || t.Input <= m.BOM {
		return false
	}
	read, non := 0, 0
	for _, s := range m.States {
		switch s {
		case 'R':
			read++
		case 'N':
			non++
		default:
			return false
		}
	}
	if read == 0 {
		return false
	}
	office := t.Entries != 0 || t.Opened != 0 || t.NonContent != 0
	paged := t.Pages != 0 || t.Attempts != 0 || m.Renders != 0 || m.Forms != 0
	switch t.Format {
	case "text", "jsonl":
		return !office && !paged && ocr == 0 && non == 0 && t.Input-m.BOM == m.Primary && t.Units >= read
	case "image":
		return !office && !paged && t.Units == 1 && read == 1 && non == 0 && ocr == 1
	case "pdf":
		return !office && non == 0 && read == t.Pages && read == t.Attempts && t.Units >= read && m.Renders <= read
	case "docx", "pptx", "hwpx", "xlsx":
		return !paged && t.Entries == m.Expected && t.Opened == read && t.NonContent == non && read >= m.Pictures
	}
	return false
}
