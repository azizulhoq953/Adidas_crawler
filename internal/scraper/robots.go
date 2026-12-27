package scraper

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// CheckRobots checks the site's robots.txt if reachable, logging a warning instead of aborting on 403/blocks.
func CheckRobots(ctx context.Context, entry string) error {
	u, err := url.Parse(entry)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.Scheme+"://"+u.Host+"/robots.txt", nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		slog.Warn("could not read robots.txt, proceeding via browser session", "err", err)
		return nil
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		slog.Warn("robots.txt returned non-200 status, proceeding via browser session", "status", res.StatusCode)
		return nil
	}

	applies := false
	rules := []string{}
	for sc := bufio.NewScanner(res.Body); sc.Scan(); {
		k, v, ok := strings.Cut(strings.SplitN(sc.Text(), "#", 2)[0], ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		if k == "user-agent" {
			if !applies && len(rules) == 0 {
				applies = v == "*"
			} else if v == "*" {
				applies = true
			}
			continue
		}
		if applies && k == "disallow" && v != "" {
			rules = append(rules, v)
		}
	}
	for _, rule := range rules {
		for _, p := range []string{u.Path, "/products/"} {
			if strings.HasPrefix(p, rule) {
				return fmt.Errorf("robots.txt disallows %s (rule %q)", p, rule)
			}
		}
	}
	return nil
}
