// Package worker runs a bounded pool of scrapers.
package worker

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"adidas-jp-crawler/internal/model"
)

type ScrapeFunc func(context.Context, string) (model.Product, error)

const maxBlocked = 5 // consecutive blocks before the run stops

// Run scrapes urls until limit unique products (including those in done) are held.
// onResult is called serially for each new product.
func Run(ctx context.Context, urls []string, done []model.Product, workers, limit int,
	scrape ScrapeFunc, blocked error, onResult func(model.Product), log *slog.Logger) ([]model.Product, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	products := append([]model.Product(nil), done...)
	have := map[string]bool{}
	skip := map[string]bool{}
	for _, p := range done {
		have[p.Number], skip[p.URL] = true, true
	}
	if len(products) >= limit {
		return products[:limit], nil
	}

	jobs := make(chan string)
	go func() {
		defer close(jobs)
		for _, u := range urls {
			if skip[u] {
				continue
			}
			select {
			case jobs <- u:
			case <-ctx.Done():
				return
			}
		}
	}()

	var mu sync.Mutex
	var wg sync.WaitGroup
	streak := 0
	for range max(workers, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				p, err := scrape(ctx, u)
				mu.Lock()
				switch {
				case ctx.Err() != nil: // shutting down or limit already reached
				case errors.Is(err, blocked):
					streak++
					log.Error("blocked", "url", u, "consecutive", streak)
					if streak >= maxBlocked {
						cancel(blocked)
					}
				case err != nil:
					log.Error("product failed", "url", u, "err", err)
				case !have[p.Number]:
					streak = 0
					have[p.Number] = true
					products = append(products, p)
					onResult(p)
					log.Info("scraped", "n", len(products), "of", limit, "product", p.Number, "missing", p.Missing())
					if len(products) >= limit {
						cancel(nil)
					}
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(products) >= limit {
		return products[:limit], nil
	}
	return products, context.Cause(ctx)
}
