package scraper

import "testing"

func TestProductPathFormats(t *testing.T) {
	for _, path := range []string{
		"/products/HB9386/",
		"/-/HB9386.html",
		"/jp/products/HB9386/",
	} {
		m := productPath.FindStringSubmatch(path)
		if m == nil || m[1] != "HB9386" {
			t.Errorf("product path %q was not recognised: %v", path, m)
		}
	}
}

func TestSameAdidasHost(t *testing.T) {
	for _, host := range []string{"shop.adidas.jp", "www.adidas.jp", "adidas.jp"} {
		if !sameAdidasHost(host, "shop.adidas.jp") {
			t.Errorf("host %q should be accepted", host)
		}
	}
	if sameAdidasHost("example.com", "shop.adidas.jp") {
		t.Error("external host should be rejected")
	}
}
