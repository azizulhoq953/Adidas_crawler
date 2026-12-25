# Backend Test Interview Guide

## Project summary
This Go project uses Chrome DevTools via `chromedp` to render JavaScript-based adidas pages. It discovers men's product links, extracts product detail fields, supports resumable checkpoints, limits concurrency, respects robots.txt, retries failures, and writes a linked Excel workbook.

## Key design decisions
- **Browser rendering:** the site uses client-side JavaScript, so a plain HTTP client is insufficient.
- **Linked workbook:** `Products`, `Size_Charts`, `Coordinated_Products`, and `User_Reviews` have separate grains.
- **Size charts:** a long format stores every size/measurement/value triple and avoids a fixed-size column schema.
- **Checkpointing:** JSON Lines records each successful product for interruption-safe reruns.
- **Responsibility:** robots.txt is checked and a shared throttle slows concurrent page loads.

## Common interview questions

### Why did you use Chrome instead of `net/http`?
The listing and detail pages require JavaScript. Chrome renders the final DOM and lets the extractor read lazy-loaded sections.

### How does the crawler discover 250 products?
It breadth-first visits the men's entry page and men's category/pagination links. It deduplicates product codes and stops at the requested limit.

### How do you prevent duplicate products?
The product code is extracted from the URL and used as a key in the worker and checkpoint loader.

### How do concurrent workers work?
The worker pool receives URLs through a job channel, limits goroutines to `-workers`, and serializes result/checkpoint updates. A shared throttle also limits browser starts.

### How does retry behavior work?
The browser loader retries normal failures with exponential backoff. HTTP 403/429 is classified as blocked. Five consecutive blocks stop the run and the partial workbook is exported.

### How does interruption recovery work?
Each successful product is appended to a JSONL checkpoint. A rerun loads unique product codes and skips already completed URLs.

### How are multiple size tables preserved?
Each table is flattened as `(product, table, sequence, size, measurement, value)`. This supports different numbers of sizes and extra measurements.

### How are reviews handled?
The DOM extractor reads date, rating, title, text, reviewer ID, and item sub-ratings. It also merges pages loaded through the site's review-more control.

### What happens if one page fails?
It is logged and retried. The run continues with other URLs rather than losing already collected products.

### How would you improve this at scale?
Use a persistent queue, distributed workers, selector observability, per-site proxy rotation only with authorization, and scheduled freshness checks. Export to a warehouse or object storage for larger datasets.

## Potential follow-up probes
- Explain the difference between graceful cancellation and hard process termination.
- Explain where data races could occur and why the worker uses a mutex.
- Explain the sheet key relationships: `Product_Number` and `Parent_Product_Number`.
- Explain why missing fields are reported separately from invalid data.
