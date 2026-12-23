package scraper

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"adidas-jp-crawler/internal/model"
	"github.com/chromedp/chromedp"
)

// Scrape renders one product page and extracts every field.
func (c *Client) Scrape(ctx context.Context, url string) (model.Product, error) {
	var p model.Product
	var ok bool
	var html string
	err := c.visit(ctx, url,
		chromedp.WaitVisible("h1", chromedp.ByQuery),
		chromedp.Evaluate(scrollJS, &ok, awaitPromise),
		chromedp.ActionFunc(func(ctx context.Context) error {
			p = model.Product{}
			// Extract, then page through reviews, merging what each step shows.
			seen := map[model.Review]bool{}
			var reviews []model.Review
			for range 30 {
				var cur model.Product
				if err := chromedp.Evaluate(c.extractCall(), &cur).Do(ctx); err != nil {
					return err
				}
				added := 0
				for _, r := range cur.Reviews {
					if !seen[r] {
						seen[r] = true
						reviews = append(reviews, r)
						added++
					}
				}
				p = cur
				var clicked bool
				if err := chromedp.Evaluate(c.moreReviewsCall(), &clicked).Do(ctx); err != nil {
					return err
				}
				if !clicked || added == 0 {
					break
				}
				if err := chromedp.Sleep(time.Second).Do(ctx); err != nil {
					return err
				}
			}
			p.Reviews = reviews
			return nil
		}),
		chromedp.OuterHTML("html", &html, chromedp.ByQuery),
	)
	if err != nil {
		return p, err
	}
	if c.cfg.DumpDir != "" && p.Number != "" {
		if err := os.MkdirAll(c.cfg.DumpDir, 0o755); err == nil {
			err = os.WriteFile(filepath.Join(c.cfg.DumpDir, p.Number+".html"), []byte(html), 0o644)
		}
		if err != nil {
			c.log.Warn("dump failed", "err", err)
		}
	}
	p.URL = url
	if p.Number == "" || p.Name == "" {
		return p, errors.New("no product number or name; page layout not recognised")
	}
	return p, nil
}

func (c *Client) extractCall() string { return extractJS + "(" + c.selectors + ")" }

func (c *Client) moreReviewsCall() string {
	return `((S) => { const find = (s, root) => { const hit = root.querySelector(s); if (hit) return hit;
	    for (const el of root.querySelectorAll('*')) { const h = el.shadowRoot && find(s, el.shadowRoot); if (h) return h; } return null; };
	  for (const s of S.reviewMore || []) { const b = find(s, document); if (b && !b.disabled) { b.click(); return true; } }
	  return false; })(` + c.selectors + ")"
}
