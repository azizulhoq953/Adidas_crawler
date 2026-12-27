# adidas-jp-crawler

Collects men's products from **adidas Japan** (`www.adidas.jp`) into a structured, four-sheet Excel workbook (`output/adidas_mens_products.xlsx`).

**Status:** Completed end-to-end crawl of **250 unique men's products** along with normalized size charts, coordinated items, and user reviews. All automated unit tests pass (`go test ./...`).

## Output Summary (`output/adidas_mens_products.xlsx`)
| Sheet | Grain | Key | Extracted Rows |
|---|---|---|---|
| `Products` | One row per product | `Product_Number` | 250 |
| `Size_Charts` | One row per size and measurement (`Table_No`, `Sequence_Order`, `Measurement_Order`) | `Product_Number` | 3,803 |
| `Coordinated_Products` | One row per suggested/coordinated item | `Parent_Product_Number` | 4,130 |
| `User_Reviews` | One row per customer review | `Product_Number` | 110 |

## Prerequisites
- **Go 1.23+**
- **Google Chrome** or **Chromium**

## How to Run (Step-by-Step)

### 1. Clone and Verify Dependencies
```bash
git clone <repository-url>
cd adidas-jp-crawler
go mod tidy
make test   # or: go test ./...