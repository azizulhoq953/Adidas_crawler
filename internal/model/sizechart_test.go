package model

import "testing"

func TestSizeCellsBothOrientations(t *testing.T) {
	across := [][]string{{"", "2XS", "XS", "O (XL)"}, {"胸囲", "80", "84", "104"}}
	down := [][]string{{"サイズ", "胸囲"}, {"2XS", "80"}, {"XS", "84"}, {"O (XL)", "104"}}
	for _, g := range [][][]string{across, down} {
		got := SizeCells([][][]string{g})
		if len(got) != 3 {
			t.Fatalf("want 3 cells, got %d", len(got))
		}
		last := got[2]
		if last.Size != "O (XL)" || last.Measurement != "胸囲" || last.Value != "104" || last.Sequence != 3 {
			t.Fatalf("bad cell: %+v", last)
		}
	}
}
