package scraper

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

var productPath = regexp.MustCompile(`/(?:products/|-/)?([A-Z0-9]{6})(?:/|\.html)(?:$|\?)`)

func sameAdidasHost(host, entryHost string) bool {
	return host == entryHost || strings.HasSuffix(host, ".adidas.jp") || host == "adidas.jp"
}

func awaitPromise(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) }

// CollectURLs walks the listing breadth-first from the entry page (pagination and
// men's category links) until want unique products are found.
func (c *Client) CollectURLs(ctx context.Context, want int) ([]string, error) {
	entry, err := url.Parse(c.cfg.EntryURL)
	if err != nil {
		return nil, err
	}
	queue := []string{c.cfg.EntryURL}
	seenPage := map[string]bool{c.cfg.EntryURL: true}
	seenID := map[string]bool{}
	var products []string

	for pages := 0; len(queue) > 0 && pages < c.cfg.MaxPages && len(products) < want; pages++ {
		page := queue[0]
		queue = queue[1:]

		var links []struct {
			Href string `json:"href"`
			Next bool   `json:"next"`
		}
		var ok bool
		err := c.visit(ctx, page,
			chromedp.Evaluate(scrollJS, &ok, awaitPromise),
			chromedp.Evaluate(`[...document.querySelectorAll('a[href]')].map(a => ({href: a.href,
				next: a.rel === 'next' || /次へ|next/i.test((a.getAttribute('aria-label') || '') + a.textContent.trim().slice(0, 10))}))`, &links))
		if errors.Is(err, ErrBlocked) || ctx.Err() != nil {
			return products, errors.Join(err, ctx.Err())
		}
		if err != nil {
			c.log.Warn("listing page failed", "url", page, "err", err)
			continue
		}
		var next []string
		for _, l := range links {
			u, err := url.Parse(l.Href)
			if err != nil || !sameAdidasHost(u.Host, entry.Host) {
				continue
			}
			u.Fragment = ""
			if m := productPath.FindStringSubmatch(u.Path); m != nil {
				if !seenID[m[1]] {
					seenID[m[1]] = true
					u.RawQuery = ""
					products = append(products, u.String())
				}
				continue
			}
			s := u.String()
			men := strings.Contains(s, "/men") || strings.Contains(s, "gender=mens")
			if (l.Next || men) && !seenPage[s] {
				seenPage[s] = true
				if l.Next {
					next = append(next, s) // finish the current listing first
				} else {
					queue = append(queue, s)
				}
			}
		}
		queue = append(next, queue...)
		c.log.Info("listing", "page", page, "products", len(products))
	}
	if len(products) == 0 {
		return nil, errors.New("no product links found; check -entry and whether the page is a block page")
	}
	return products, nil
}
