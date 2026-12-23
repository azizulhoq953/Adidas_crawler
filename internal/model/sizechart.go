package model

import (
	"regexp"
	"strings"
)

type SizeCell struct {
	Table, Sequence, MeasurementOrder int
	Size, Measurement, Value          string
}

var sizeLabel = regexp.MustCompile(`(?i)^(J/)?([2-9]?X{0,3}[SL]|M|O|XO|[2-9]XO|F|OSF[A-Z]?|\d{2,3}(\.5)?(cm)?)(\s*[(（].*[)）])?$`)

// SizeCells flattens grids to one record per (size, measurement), keeping page order.
// Sizes may run across the header row or down the first column.
func SizeCells(grids [][][]string) []SizeCell {
	var out []SizeCell
	for t, g := range grids {
		if len(g) < 2 || len(g[0]) < 2 {
			continue
		}
		across := isSizeRow(g[0][1:])
		if !across {
			g = transpose(g)
		}
		for col := 1; col < len(g[0]); col++ {
			for row := 1; row < len(g); row++ {
				c := SizeCell{Table: t + 1, Sequence: col, MeasurementOrder: row,
					Size: g[0][col], Measurement: g[row][0]}
				if col < len(g[row]) {
					c.Value = g[row][col]
				}
				out = append(out, c)
			}
		}
	}
	return out
}

func isSizeRow(cells []string) bool {
	n := 0
	for _, c := range cells {
		if sizeLabel.MatchString(strings.TrimSpace(c)) {
			n++
		}
	}
	return n*2 > len(cells)
}

func transpose(g [][]string) [][]string {
	w := 0
	for _, r := range g {
		w = max(w, len(r))
	}
	out := make([][]string, w)
	for i := range out {
		out[i] = make([]string, len(g))
		for j, r := range g {
			if i < len(r) {
				out[i][j] = r[i]
			}
		}
	}
	return out
}
