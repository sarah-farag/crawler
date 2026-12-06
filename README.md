# crawler

A concurrent web crawler in Go. Give it a starting URL and it visits every page on the same host, recording each page and the links on it. Links to other hosts, including subdomains, are recorded but not followed.

## Run it

Requires Go 1.24 or newer.

```
go run . https://crawlme.monzo.com/
```

Results are written to `results.csv`. See the [runbook](RUNBOOK.md) for more examples and troubleshooting.

| Flag | Default | Meaning |
| --- | --- | --- |
| `-workers` | 8 | Pages downloaded at the same time |
| `-timeout` | 10s | Time limit for one page |
| `-output` | results.csv | Where to write the results |
| `-max-pages` | no limit | Stop after this many pages |
| `-max-duration` | no limit | Stop after this long, e.g. `2m` |

Flags go before the URL.

## Output

One row per link, with the columns `page`, `link` and `error`. A page with no links, or one that failed, gets a single row.

## How it works

| Package | Job |
| --- | --- |
| `config` | read and check the settings |
| `fetch` | download a page |
| `extract` | find the links in the HTML |
| `urlnorm` | the URL rules: resolve, normalise, same host, crawlable |
| `crawl` | run the crawl |

A **coordinator** keeps the list of pages to visit and the pages already seen. A pool of **workers** download pages and hand the results back. Only the coordinator changes the shared state, so nothing needs a lock.

The crawl ends when there are no pages left to visit **and** no worker is still busy. Ctrl-C or `-max-duration` stops it early; the results found so far are still saved.

## Decisions

- **Same host only.** `www.` and other subdomains count as different sites.
- **Same page:** URLs that differ only in letter case, a `#fragment` or a default port are treated as one page. Query strings are kept.
- **Each page is fetched once:** pages are marked as seen when they are queued.
- **Failed pages** (errors, non-HTML, non-2xx) are recorded, and the crawl carries on. Retrying is left to the caller.
- **Standard library first:** only `golang.org/x/net/html` is used by the crawler itself. testify and gomock are used in tests only.

## Limitations

- No robots.txt support and no rate limiting
- No retries
- Redirects are followed automatically, even to other hosts
- Links added by JavaScript are not seen
- Everything is kept in memory

## Tests

```
go test ./...
```

Every package is tested without the internet: a local test server for `fetch`, and a gomock fetcher for `crawl`.