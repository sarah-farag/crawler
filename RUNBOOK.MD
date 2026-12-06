# Runbook

How to build, run, stop and troubleshoot the crawler. For what it is and why it works this way, see the [README](README.md).

## Prerequisites

- Go 1.24 or newer: check with `go version`
- Windows, macOS or Linux. Examples below use PowerShell on Windows; on macOS and Linux drop the `.exe`.

## Build

```
go build -o crawler.exe .
```

## Run

Flags come **first**, then exactly one seed URL. A flag placed after the URL is an error.

```
./crawler.exe https://crawlme.monzo.com/
```

Common combinations:

| Goal | Command |
| --- | --- |
| Quick test run | `./crawler.exe -max-pages 200 https://crawlme.monzo.com/` |
| Faster full crawl | `./crawler.exe -workers 16 https://crawlme.monzo.com/` |
| Stop after two minutes | `./crawler.exe -max-duration 2m https://crawlme.monzo.com/` |
| Slow site | `./crawler.exe -timeout 30s https://example.com/` |
| Choose the output file | `./crawler.exe -output monzo.csv https://crawlme.monzo.com/` |

Run `./crawler.exe -h` to list every flag with its default.

The seed must include `http://` or `https://`. `monzo.com` on its own is rejected.

## Reading the results

Results go to the CSV file (default `results.csv`), with the columns `page`, `link`, `error`. Nothing but a one-line summary is printed on screen.

Useful PowerShell commands:

```
# how many rows
(Import-Csv results.csv).Count

# how many different pages were visited
(Import-Csv results.csv | Select-Object -ExpandProperty page -Unique).Count

# every page that failed, and why
Import-Csv results.csv | Where-Object { $_.error } | Select-Object page, error

# every page that links to /about
Import-Csv results.csv | Where-Object { $_.link -like "*/about" } | Select-Object -ExpandProperty page -Unique
```

The file can also be opened directly in Excel or Google Sheets.

## Stopping a crawl

| Method | Results saved? |
| --- | --- |
| Ctrl-C in the terminal | Yes: work in progress finishes, the CSV is flushed and closed |
| `-max-pages` or `-max-duration` | Yes: the crawl stops by itself |
| Closing the window, Task Manager, `Stop-Process -Name crawler` | Not reliably: the last rows may be missing or cut off |

Prefer Ctrl-C or the limit flags.

## Exit codes and messages

| Situation | On screen | Exit code |
| --- | --- | --- |
| Crawl finished | `results written to results.csv` | 0 |
| `-max-duration` reached | `stopped after 2m0s (max-duration)` then `results written to …` | 0 |
| Ctrl-C | `crawler: context canceled` | 1 (results are still saved) |
| Bad flag or seed | the reason, e.g. `crawler: seed URL must start with http:// or https://` | 1 |
| Output file cannot be created | `crawler: create output file: …` | 1 |

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| `expected exactly one seed URL` | No URL, two URLs, or a flag after the URL | Put all flags before a single URL |
| `seed URL must start with http:// or https://` | Typed `monzo.com` | Use `https://monzo.com/` |
| `create output file` error | The folder in `-output` does not exist, or the file is open in Excel | Create the folder, or close the file |
| The crawl runs for a very long time | The site is large (crawlme.monzo.com has tens of thousands of pages) | Add `-max-pages` or `-max-duration`, or raise `-workers` |
| Many `context deadline exceeded` errors in the CSV | The site is slow | Raise `-timeout`, or lower `-workers` |
| Many `unexpected status code: 429` or `503` errors | The site is rate-limiting the crawler | Lower `-workers`; there is no built-in rate limit yet |
| Many `not a web page` errors | Links to PDFs, images or downloads | Expected; these are skipped on purpose |

## Development

### Tests

```
go test ./...
go test ./... -v
```

Coverage report (keep the quotes in PowerShell, otherwise the argument is split at the dot):

```
go test ./... "-coverprofile=coverage.out"
go tool cover -func=coverage.out
go tool cover -html=coverage.out
```

### Concurrency checks

Run the crawl tests many times to shake out timing problems:

```
go test ./internal/crawl -count=20
```

The race detector is the strongest check:

```
go test -race ./...
```

On Windows it needs cgo and a C compiler such as MinGW-w64. Without one, Go reports that cgo is not enabled; in that case run it on macOS, Linux or in CI instead.

### Regenerating the fetcher mock

`internal/crawl/mock_fetcher_test.go` is generated from the `Fetcher` interface. After changing that interface:

```
go install go.uber.org/mock/mockgen@latest
go generate ./...
```

