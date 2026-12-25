package model

import "testing"

func TestMissingReportsEmptyRequirements(t *testing.T) {
	p := Product{Name: "Test", ReviewCount: "12"}
	got := p.Missing()
	if len(got) == 0 {
		t.Fatal("Missing() returned no gaps")
	}

	foundReviews := false
	for _, field := range got {
		if field == "reviews" {
			foundReviews = true
		}
	}
	if !foundReviews {
		t.Fatalf("Missing() = %v, want reviews", got)
	}
}
