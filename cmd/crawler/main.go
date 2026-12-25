package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"adidas-jp-crawler/internal/config"
	"adidas-jp-crawler/internal/exporter"
	"adidas-jp-crawler/internal/model"
	"adidas-jp-crawler/internal/scraper"
	"adidas-jp-crawler/internal/worker"
)

func main() {
	var c config.Config
	flag.StringVar(&c.EntryURL, "entry", "https://shop.adidas.jp/men/", "listing entry URL")
	flag.StringVar(&c.OutputPath, "out", "output/adidas_mens_products.xlsx", "workbook path")
	flag.StringVar(&c.Checkpoint, "checkpoint", "output/checkpoint.jsonl", "resume file")
	flag.StringVar(&c.Selectors, "selectors", "", "JSON file replacing the built-in selectors")
	flag.StringVar(&c.DumpDir, "dump", "", "save rendered product HTML to this directory")
	flag.StringVar(&c.ChromePath, "chrome", "", "path to Chrome/Chromium")
	flag.StringVar(&c.UserAgent, "user-agent", "", "override the browser user agent")
	flag.IntVar(&c.Limit, "limit", 250, "unique products to collect")
	flag.IntVar(&c.Workers, "workers", 5, "concurrent tabs")
	flag.IntVar(&c.Retries, "retries", 2, "retries per page")
	flag.IntVar(&c.MaxPages, "max-pages", 80, "maximum listing pages")
	flag.DurationVar(&c.Delay, "delay", 1500*time.Millisecond, "minimum gap between page loads")
	flag.DurationVar(&c.Timeout, "timeout", 60*time.Second, "per-page timeout")
	flag.BoolVar(&c.Headless, "headless", true, "run without a window")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(c, log); err != nil {
		log.Error("run ended with error", "err", err)
		os.Exit(1)
	}
}

func run(c config.Config, log *slog.Logger) error {
	if c.Limit < 1 || c.Workers < 1 {
		return errors.New("-limit and -workers must be at least 1")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := scraper.CheckRobots(ctx, c.EntryURL); err != nil {
		return err
	}
	done, err := loadCheckpoint(c.Checkpoint)
	if err != nil {
		return err
	}
	products := done
	var crawlErr error
	if len(done) < c.Limit {
		client, err := scraper.New(ctx, c, log)
		if err != nil {
			return err
		}
		defer client.Close()

		// Extra candidates cover failures and dead links.
		urls, err := client.CollectURLs(ctx, c.Limit+c.Limit/4)
		if err != nil {
			return err
		}
		if len(urls) == 0 {
			return errors.New("no product URLs found")
		}
		if err := os.MkdirAll(filepath.Dir(c.Checkpoint), 0o755); err != nil {
			return err
		}
		cp, err := os.OpenFile(c.Checkpoint, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer cp.Close()
		enc := json.NewEncoder(cp)
		products, crawlErr = worker.Run(ctx, urls, done, c.Workers, c.Limit, client.Scrape, scraper.ErrBlocked,
			func(p model.Product) {
				if err := enc.Encode(p); err != nil {
					log.Warn("checkpoint write failed", "err", err)
				}
			}, log)
	}
	if len(products) > c.Limit {
		products = products[:c.Limit]
	}
	if len(products) == 0 {
		return errors.Join(errors.New("nothing collected"), crawlErr)
	}
	// Export even after Ctrl+C or a block, so partial work is kept.
	if err := exporter.Write(c.OutputPath, products); err != nil {
		return err
	}
	log.Info("workbook written", "path", c.OutputPath, "products", len(products))
	if len(products) < c.Limit {
		return errors.Join(fmt.Errorf("only %d of %d products", len(products), c.Limit), crawlErr)
	}
	return nil
}

func loadCheckpoint(path string) ([]model.Product, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []model.Product
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		var p model.Product
		if json.Unmarshal(sc.Bytes(), &p) == nil && p.Number != "" && !seen[p.Number] {
			seen[p.Number] = true
			out = append(out, p)
		}
	}
	return out, sc.Err()
}
