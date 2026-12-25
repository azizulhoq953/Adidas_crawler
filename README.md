# adidas-jp-crawler

Collects men's products from adidas Japan into a four-sheet Excel workbook.

**Status:** automated unit tests cover path handling and workbook structure. Live verification is currently blocked by HTTP 403 responses from this network; do not report a 250-product result until an authorized run completes successfully.

## Setup and run
Needs Go 1.23+ and Google Chrome or Chromium.

    go mod tidy        # creates go.sum
    go test ./...
    go run ./cmd/crawler -limit=3 -workers=1 -dump=output/html   # calibration run
    rm -f output/checkpoint.jsonl
    go run ./cmd/crawler -limit=250 -workers=5

Other flags: `-entry -out -checkpoint -selectors -chrome -headless=false -delay -timeout -retries -max-pages -user-agent`.

## Calibrating
After the calibration run, check the `Missing_Fields` column. For each gap, find the element in `output/html/<code>.html` (or DevTools), edit a copy of `internal/scraper/selectors.json`, and pass it with `-selectors=my.json`. No rebuild needed. Coordinated items and the size chart also fall back to searching by section heading.

`Missing_Fields` does not cover every field: check ratings, sub-ratings, recommended rate, special functions and coordinated products by hand against a product page that has them.

## Architecture
- `scraper`: real Chrome through chromedp, since pages render with JavaScript. Each page is a new tab; a shared throttle spaces all page loads; failures retry with exponential backoff.
- `listing.go`: breadth-first walk of pagination and men's category links, deduplicated by product code.
- `extract.js`: reads the DOM (including shadow roots) with JSON-LD as fallback.
- `worker`: bounded pool that stops at the limit, or after 5 consecutive HTTP 403/429 responses.
- Progress is appended to `checkpoint.jsonl`, so a rerun resumes. Ctrl+C still writes the workbook. Delete the checkpoint to start fresh or after changing selectors.

## Spreadsheet design
| Sheet | Grain | Key |
|---|---|---|
| Products | one per product | Product_Number |
| Size_Charts | one per size and measurement, ordered by Table_No, Sequence_Order, Measurement_Order | Product_Number |
| Coordinated_Products | one per suggested item | Parent_Product_Number |
| User_Reviews | one per review | Product_Number |

The long size chart format keeps any number of sizes and measurements without changing columns.

## Submission checklist
- Run the crawler with `-limit=250 -workers=5`.
- Keep the final workbook at `output/adidas_mens_products.xlsx`.
- Submit both the workbook and the GitHub source repository.
- Review `Missing_Fields` and all secondary sheets before submission.
- The workbook intentionally separates size-chart rows and reviews instead of storing them as fragile free-text blobs.

## Responsible use
The crawler checks `robots.txt`, rate-limits itself and does not try to get around bot protection or CAPTCHAs. If the site blocks it, stop and check the site's terms or ask whoever set the assessment. Reviews contain user nicknames, so don't publish the output.
