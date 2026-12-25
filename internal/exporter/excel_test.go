package exporter

import (
	"path/filepath"
	"testing"

	"adidas-jp-crawler/internal/model"
	"github.com/xuri/excelize/v2"
)

func TestWriteCreatesRequiredSheets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "products.xlsx")
	products := []model.Product{{
		Number: "HB9386",
		URL:    "https://shop.adidas.jp/products/HB9386/",
		Name:   "ALPHASKIN TEAM",
		Price:  "¥3,072",
		Sizes:  []string{"M", "L"},
		SizeTables: [][][]string{{
			{"", "M", "L"},
			{"Chest", "82.5", "86"},
		}},
		Coordinated: []model.Coordinated{{
			Name: "Pants", Price: "¥2,746", Number: "AA1234",
			ImageURL: "https://example.com/pants.jpg",
			URL:      "https://shop.adidas.jp/products/AA1234/",
		}},
		Reviews: []model.Review{{
			Date: "2026-01-01", Rating: "5", Title: "Good", Description: "Comfortable",
			ReviewerID: "tester", SubRatings: "Quality: 5",
		}},
		Keywords: []string{"running", "training"},
	}}

	if err := Write(path, products); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	f, err := excelize.OpenFile(path)
	if err != nil {
		t.Fatalf("OpenFile() error = %v", err)
	}
	defer f.Close()

	want := []string{"Products", "Size_Charts", "Coordinated_Products", "User_Reviews"}
	got := f.GetSheetList()
	if len(got) != len(want) {
		t.Fatalf("sheets = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sheets = %v, want %v", got, want)
		}
	}
}
