// Package scraper drives a real browser to collect product data.
package scraper

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"strings"
	"sync"
	"time"

	"adidas-jp-crawler/internal/config"

	"github.com/chromedp/chromedp"
)

//go:embed selectors.json
var defaultSelectors []byte

var (
	ErrBlocked  = errors.New("blocked by the site")
	ErrNotFound = errors.New("page not found")
)

type Client struct {
	cfg       config.Config
	log       *slog.Logger
	selectors string
	browser   context.Context
	cancel    func()
	mu        sync.Mutex
	next      time.Time // earliest start of the next page load, shared by all workers
}

func New(ctx context.Context, cfg config.Config, log *slog.Logger) (*Client, error) {
	raw := defaultSelectors
	if cfg.Selectors != "" {
		b, err := os.ReadFile(cfg.Selectors)
		if err != nil {
			return nil, err
		}
		raw = b
	}
	var check map[string][]string
	if err := json.Unmarshal(raw, &check); err != nil {
		return nil, fmt.Errorf("selectors: %w", err)
	}

	remoteURL := "http://127.0.0.1:9222"
	log.Info("connecting to existing Chrome debugging session", "url", remoteURL)
	alloc, stopAlloc := chromedp.NewRemoteAllocator(ctx, remoteURL)

	// The library logs protocol noise from newer Chrome versions; keep it at debug level.
	quiet := func(format string, args ...any) { log.Debug(fmt.Sprintf(format, args...)) }
	browser, stop := chromedp.NewContext(alloc, chromedp.WithErrorf(quiet))
	c := &Client{cfg: cfg, log: log, selectors: string(raw), browser: browser,
		cancel: func() { stop(); stopAlloc() }}
	if err := chromedp.Run(browser); err != nil {
		c.cancel()
		return nil, fmt.Errorf("start browser: %w", err)
	}
	return c, nil
}

func (c *Client) Close() { c.cancel() }

func (c *Client) throttle(ctx context.Context) error {
	c.mu.Lock()
	start := c.next
	if now := time.Now(); start.Before(now) {
		start = now
	}
	c.next = start.Add(c.cfg.Delay + rand.N(c.cfg.Delay/2+1))
	c.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Until(start)):
		return nil
	}
}

// visit opens url and runs actions, retrying with exponential backoff.
func (c *Client) visit(ctx context.Context, url string, actions ...chromedp.Action) error {
	var err error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			wait := time.Duration(1<<attempt) * time.Second
			c.log.Warn("retrying", "url", url, "attempt", attempt, "wait", wait, "err", err)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
		}
		if err = c.throttle(ctx); err != nil {
			return err
		}
		if err = c.load(ctx, url, actions); err == nil || errors.Is(err, ErrNotFound) || ctx.Err() != nil {
			return err
		}
	}
	return err
}

func (c *Client) load(ctx context.Context, url string, actions []chromedp.Action) error {
	targets, err := chromedp.Targets(c.browser)
	if err != nil {
		return err
	}

	var tab context.Context
	var closeTab context.CancelFunc
	reused := false

	for _, t := range targets {
		if t.Type == "page" && !strings.HasPrefix(t.URL, "chrome://") && !strings.HasPrefix(t.URL, "chrome-extension://") && !strings.HasPrefix(t.URL, "devtools://") {
			tab, closeTab = chromedp.NewContext(c.browser, chromedp.WithTargetID(t.TargetID))
			reused = true
			break
		}
	}

	if !reused {
		tab, closeTab = chromedp.NewContext(c.browser)
	}
	defer func() {
		if !reused && closeTab != nil {
			closeTab()
		}
	}()

	if err := chromedp.Run(tab); err != nil {
		return err
	}

	tab, cancel := context.WithTimeout(tab, c.cfg.Timeout)
	defer cancel()

	resp, err := chromedp.RunResponse(tab, chromedp.Navigate(url))
	if err != nil {
		return err
	}
	if resp != nil {
		switch {
		case resp.Status == 403 || resp.Status == 429:
			return fmt.Errorf("%w: HTTP %d", ErrBlocked, resp.Status)
		case resp.Status == 404 || resp.Status == 410:
			return ErrNotFound
		case resp.Status >= 400:
			return fmt.Errorf("HTTP %d", resp.Status)
		}
	}

	// Dismiss Japanese cookie consent modal ("上記に同意する") if it appears.
	var dismissed bool
	_ = chromedp.Run(tab, chromedp.Evaluate(`(() => {
		const btn = [...document.querySelectorAll('button')].find(b => /上記に同意する|同意する|Accept/i.test(b.innerText));
		if (btn) { btn.click(); return true; }
		return false;
	})()`, &dismissed))

	return chromedp.Run(tab, actions...)
}

// Scroll down in steps so lazy-loaded sections render.
const scrollJS = `(async () => {
  for (let y = 0; y < document.body.scrollHeight && y < 30000; y += 700) {
    window.scrollTo(0, y); await new Promise(r => setTimeout(r, 150));
  }
  await new Promise(r => setTimeout(r, 800));
  return true;
})()`
