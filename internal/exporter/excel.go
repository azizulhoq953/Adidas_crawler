// Package exporter writes the workbook.
package exporter

import (
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"adidas-jp-crawler/internal/model"
	"github.com/xuri/excelize/v2"
)

type sheet struct {
	name    string
	headers []string
	widths  []float64
	rows    [][]any
}

// Write creates the four linked sheets.
func Write(path string, products []model.Product) error {
	info := &sheet{name: "Products",
		headers: []string{"Product_Number", "URL", "Breadcrumb", "Category", "Product_Name", "Price_Tax_Incl", "Original_Price", "On_Sale", "Image_URLs", "Available_Sizes", "Sense_of_Size", "Description_Title", "Description", "Description_Bullets", "Special_Functions", "Overall_Rating", "Review_Count", "Recommended_Rate", "Item_Ratings", "Keywords", "Missing_Fields"},
		widths:  []float64{16, 45, 35, 18, 35, 14, 14, 9, 50, 22, 14, 30, 60, 60, 50, 10, 10, 12, 40, 50, 25}}
	sizes := &sheet{name: "Size_Charts",
		headers: []string{"Product_Number", "Table_No", "Sequence_Order", "Size_Label", "Measurement_Order", "Measurement_Type", "Value"},
		widths:  []float64{16, 10, 16, 14, 18, 24, 14}}
	coord := &sheet{name: "Coordinated_Products",
		headers: []string{"Parent_Product_Number", "Name", "Price", "Product_Number", "Image_URL", "Page_URL"},
		widths:  []float64{22, 40, 14, 16, 60, 50}}
	reviews := &sheet{name: "User_Reviews",
		headers: []string{"Product_Number", "Date", "Reviewer_ID", "Rating", "Title", "Description", "Sub_Ratings"},
		widths:  []float64{16, 14, 20, 10, 30, 80, 40}}

	join := func(s []string, sep string) string { return strings.Join(s, sep) }
	for _, p := range products {
		var fns, subs []string
		for _, f := range p.Functions {
			fns = append(fns, f.Name+": "+f.Description)
		}
		for _, s := range p.SubRatings {
			subs = append(subs, s.Label+": "+s.Score)
		}
		info.rows = append(info.rows, []any{p.Number, p.URL, join(p.Breadcrumb, " / "), p.Category, p.Name, p.Price, p.OriginalPrice, p.OnSale, join(p.ImageURLs, "\n"), join(p.Sizes, ", "), p.SizeSense, p.DescTitle, p.Description, join(p.Bullets, "\n"), join(fns, "\n"), p.Rating, p.ReviewCount, p.RecommendRate, join(subs, "\n"), join(p.Keywords, ", "), join(p.Missing(), ", ")})
		for _, c := range model.SizeCells(p.SizeTables) {
			sizes.rows = append(sizes.rows, []any{p.Number, c.Table, c.Sequence, c.Size, c.MeasurementOrder, c.Measurement, c.Value})
		}
		for _, c := range p.Coordinated {
			coord.rows = append(coord.rows, []any{p.Number, c.Name, c.Price, c.Number, c.ImageURL, c.URL})
		}
		for _, r := range p.Reviews {
			reviews.rows = append(reviews.rows, []any{p.Number, r.Date, r.ReviewerID, r.Rating, r.Title, r.Description, r.SubRatings})
		}
	}

	f := excelize.NewFile()
	defer f.Close()
	head, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1F1F1F"}},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	if err != nil {
		return err
	}
	for i, s := range []*sheet{info, sizes, coord, reviews} {
		if i == 0 {
			err = f.SetSheetName("Sheet1", s.name)
		} else {
			_, err = f.NewSheet(s.name)
		}
		if err != nil {
			return err
		}
		if err := s.write(f, head); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return f.SaveAs(path)
}

func (s *sheet) write(f *excelize.File, head int) error {
	w, err := f.NewStreamWriter(s.name)
	if err != nil {
		return err
	}
	for i, width := range s.widths { // must precede rows
		if err := w.SetColWidth(i+1, i+1, width); err != nil {
			return err
		}
	}
	if err := w.SetPanes(&excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return err
	}
	hdr := make([]any, len(s.headers))
	for i, h := range s.headers {
		hdr[i] = excelize.Cell{StyleID: head, Value: h}
	}
	if err := w.SetRow("A1", hdr); err != nil {
		return err
	}
	for i, row := range s.rows {
		for j, v := range row {
			if str, ok := v.(string); ok && utf8.RuneCountInString(str) > 32000 { // Excel cell limit
				row[j] = string([]rune(str)[:32000])
			}
		}
		cell, err := excelize.CoordinatesToCellName(1, i+2)
		if err != nil {
			return err
		}
		if err := w.SetRow(cell, row); err != nil {
			return err
		}
	}
	if err := w.Flush(); err != nil {
		return err
	}
	last, err := excelize.CoordinatesToCellName(len(s.headers), len(s.rows)+1)
	if err != nil {
		return err
	}
	return f.AutoFilter(s.name, "A1:"+last, nil)
}
