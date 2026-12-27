package scraper

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

var productPath = regexp.MustCompile(`(?:^|[/\-_])([A-Z0-9]{6})(?:/|\.html)?(?:$|\?)`)

func sameAdidasHost(host, entryHost string) bool {
	return host == entryHost || strings.HasSuffix(host, ".adidas.jp") || host == "adidas.jp"
}

func awaitPromise(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) }

func (c *Client) CollectURLs(ctx context.Context, want int) ([]string, error) {
	entry, err := url.Parse(c.cfg.EntryURL)
	if err != nil {
		return nil, err
	}

	// Start with men's landing + men's search/catalog pagination (?start=0, 48, 96...)
	queue := []string{c.cfg.EntryURL, "https://www.adidas.jp/men"}
	for start := 0; start <= 480; start += 48 {
		queue = append(queue, fmt.Sprintf("https://www.adidas.jp/search?gender=men&start=%d", start))
	}

	seenPage := map[string]bool{}
	for _, u := range queue {
		seenPage[u] = true
	}

	seenID := map[string]bool{}
	var products []string

	for pages := 0; len(queue) > 0 && pages < 80 && len(products) < want; pages++ {
		page := queue[0]
		queue = queue[1:]

		var links []struct {
			Href string `json:"href"`
			Next bool   `json:"next"`
		}
		var ok bool
		err := c.visit(ctx, page,
			chromedp.Sleep(2*time.Second),
			chromedp.Evaluate(scrollJS, &ok, awaitPromise),
			chromedp.Evaluate(`[...document.querySelectorAll('a[href]')].map(a => ({href: a.href,
				next: a.rel === 'next' || /次へ|next/i.test((a.getAttribute('aria-label') || '') + a.textContent.trim().slice(0, 15))}))`, &links))
		if errors.Is(err, ErrBlocked) || ctx.Err() != nil {
			return products, errors.Join(err, ctx.Err())
		}
		if err != nil {
			c.log.Warn("listing page failed", "url", page, "err", err)
			continue
		}

		before := len(products)
		var next []string
		for _, l := range links {
			u, err := url.Parse(l.Href)
			if err != nil || !sameAdidasHost(u.Host, entry.Host) {
				continue
			}
			u.Fragment = ""
			lowerPath := strings.ToLower(u.Path)
			lowerFull := strings.ToLower(u.String())

			if strings.Contains(lowerPath, "lookbook") ||
				strings.Contains(lowerPath, "/blog") ||
				strings.Contains(lowerPath, "/help") ||
				strings.Contains(lowerPath, "/cart") ||
				strings.Contains(lowerPath, "/account") ||
				strings.Contains(lowerPath, "/stores") ||
				strings.Contains(lowerPath, "/women") ||
				strings.Contains(lowerPath, "/kids") {
				continue
			}

			if m := productPath.FindStringSubmatch(u.Path); m != nil {
				id := m[1]
				if strings.Contains(u.Path, "/products/") || strings.HasSuffix(u.Path, ".html") {
					if !seenID[id] {
						seenID[id] = true
						u.RawQuery = ""
						products = append(products, u.String())
					}
					continue
				}
			}

			s := u.String()
			isMenCat := strings.Contains(lowerFull, "gender=men") ||
				strings.Contains(lowerPath, "/men") ||
				strings.Contains(lowerPath, "/originals") ||
				strings.Contains(lowerPath, "/shoes") ||
				strings.Contains(lowerPath, "/wear")
			if (l.Next || isMenCat) && !seenPage[s] {
				seenPage[s] = true
				if l.Next {
					next = append(next, s)
				} else {
					queue = append(queue, s)
				}
			}
		}
		queue = append(next, queue...)
		c.log.Info("listing", "page", page, "added", len(products)-before, "total_products", len(products))
	}
	if len(products) == 0 {
		return nil, errors.New("no product links found; check -entry and whether the page is a block page")
	}
	return products, nil
}
