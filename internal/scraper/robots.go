package scraper

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// CheckRobots fails if the "*" group disallows the entry path or product pages.
// Only plain prefix rules are understood.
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
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("could not read robots.txt: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("robots.txt returned HTTP %d", res.StatusCode)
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
