package main

import "doxim.local/ecm/coverage"

func (b *builder) begin(n int) {
	if n < 1 || n > 50001 {
		b.missing("검사 개수 미확인")
		return
	}
	b.c.Inventory.Expected = n
	b.states = make([]byte, n)
	for i := range b.states {
		b.states[i] = '-'
	}
}
func (b *builder) mark(i int, k byte) {
	if i < 0 || i >= len(b.states) || b.states[i] != '-' {
		b.missing("판독 순서 또는 대상 개수 오류")
		return
	}
	b.states[i] = k
}
func (b *builder) checked(i, before int) {
	if b.issues != before || b.c.Exclusion != nil {
		b.mark(i, 'F')
	} else {
		b.mark(i, 'R')
	}
}
func (b *builder) unsupported(i int, note string) {
	b.missing(note)
	b.mark(i, 'U')
}
func (b *builder) final() {
	b.c.Inventory.States = string(b.states)
	b.c.Inventory.Primary = b.c.Text - b.c.Decoded
	b.c.Inventory.Decoded = b.c.Decoded
}
func (c *Coverage) totals() coverage.Totals {
	return coverage.Totals{Format: c.Format, Input: c.Bytes, Units: c.Units, Read: c.Read, Entries: c.PartsTotal, Opened: c.PartsOpened, NonContent: c.PartsIgnored, Pages: c.PagesTotal, Attempts: c.PagesAttempted, Added: c.Decoded, Inventory: c.Inventory}
}
