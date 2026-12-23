// Package model defines the extracted data.
package model

type Product struct {
	URL           string        `json:"url"`
	Number        string        `json:"number"`
	Name          string        `json:"name"`
	Category      string        `json:"category"`
	Breadcrumb    []string      `json:"breadcrumb"`
	Price         string        `json:"price"`
	OriginalPrice string        `json:"originalPrice"`
	OnSale        bool          `json:"onSale"`
	ImageURLs     []string      `json:"imageUrls"`
	Sizes         []string      `json:"sizes"`
	SizeSense     string        `json:"sizeSense"`
	DescTitle     string        `json:"descTitle"`
	Description   string        `json:"description"`
	Bullets       []string      `json:"bullets"`
	Functions     []Function    `json:"functions"`
	SizeTables    [][][]string  `json:"sizeTables"` // raw grids, in page order
	Coordinated   []Coordinated `json:"coordinated"`
	Rating        string        `json:"rating"`
	ReviewCount   string        `json:"reviewCount"`
	RecommendRate string        `json:"recommendRate"`
	SubRatings    []SubRating   `json:"subRatings"`
	Reviews       []Review      `json:"reviews"`
	Keywords      []string      `json:"keywords"`
}

type Function struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Coordinated struct {
	Name     string `json:"name"`
	Price    string `json:"price"`
	Number   string `json:"number"`
	ImageURL string `json:"imageUrl"`
	URL      string `json:"url"`
}

type SubRating struct {
	Label string `json:"label"`
	Score string `json:"score"`
}

type Review struct {
	Date        string `json:"date"`
	Rating      string `json:"rating"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ReviewerID  string `json:"reviewerId"`
	SubRatings  string `json:"subRatings"`
}

// Missing lists fields that came back empty, so gaps are visible in the output.
func (p *Product) Missing() []string {
	var m []string
	check := func(name string, empty bool) {
		if empty {
			m = append(m, name)
		}
	}
	check("name", p.Name == "")
	check("price", p.Price == "")
	check("breadcrumb", len(p.Breadcrumb) == 0)
	check("category", p.Category == "")
	check("images", len(p.ImageURLs) == 0)
	check("sizes", len(p.Sizes) == 0)
	check("size_sense", p.SizeSense == "")
	check("description", p.Description == "")
	check("size_chart", len(p.SizeTables) == 0)
	check("keywords", len(p.Keywords) == 0)
	check("reviews", p.ReviewCount != "" && p.ReviewCount != "0" && len(p.Reviews) == 0)
	return m
}
