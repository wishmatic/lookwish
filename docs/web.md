# Web commands

Every `web` command calls NanoGPT, so each request is billed there. `--json` prints a stable,
snake-case object; without it the commands print readable text.

## search

```sh
lookwish web search "go generics" --provider exa
```

Sends the query to NanoGPT's search endpoint (`POST /api/web`). NanoGPT uses `linkup` when
`--provider` is unset.

- `--provider` (string): `linkup` (default), `tavily`, `exa`, `kagi`, `perplexity`, `valyu`,
  `brave`, `sofya`, or `firecrawl`.
- `--depth` (string, default `standard`): search depth.
- `--output-type` (string, default `searchResults`): `searchResults`, `sourcedAnswer`, or
  `structured`.
- `--json`: print one JSON object with the request metadata and `data`.

The text output prints the resolved provider, operation, depth, timestamp, cost, then the `data`
payload as JSON, since the payload shape depends on `--output-type`.

## scrape

```sh
lookwish web scrape https://example.com https://example.org
lookwish web scrape --firecrawl https://example.com --format markdown
```

Without `--firecrawl`, scrapes 1 to 5 URLs through `POST /api/scrape-urls` with NanoGPT's routing.

- `--provider` (string, default `auto`): `auto` or `linkup`. `auto` routes between the crawler and
  Linkup.
- `--stealth` (bool): route through a stealth proxy; $0.0075 per successfully scraped URL instead of
  $0.0015 (5x). NanoGPT reserves $0.375 per URL up front and refunds the unused part.
- `--json`: print one JSON object with each result and the upstream summary.

With `--firecrawl`, scrapes exactly one URL through `POST /api/v1/firecrawl` and prints the Firecrawl
response as JSON. NanoGPT does not document that response shape, so it is passed through unchanged.

- `--format` (string, repeatable): such as `markdown` or `html`.
- `--proxy` (string): Firecrawl proxy tier, `basic` or `stealth`.
- `--only-main-content` (bool): drop navigation, footers, and other boilerplate.
- `--only-clean-content` (bool): run NanoGPT's extra cleanup pass.

## map

```sh
lookwish web map https://example.com --limit 20
```

Lists the URLs Firecrawl can discover on a site. Prints the Firecrawl response as JSON.

- `--sitemap` (string): `include`, `skip`, or `only`.
- `--limit` (int): maximum URLs to return.

## crawl

```sh
lookwish web crawl https://example.com --limit 5
```

Crawls a site and returns the pages Firecrawl scraped. Prints the Firecrawl response as JSON.

- `--format` (string, repeatable): such as `markdown` or `html`.
- `--proxy` (string): Firecrawl proxy tier, `basic` or `stealth`.
- `--only-main-content` (bool): drop navigation, footers, and other boilerplate.
- `--only-clean-content` (bool): run NanoGPT's extra cleanup pass.
- `--sitemap` (string): `include`, `skip`, or `only`.
- `--limit` (int): maximum pages to crawl.
- `--crawl-entire-domain` (bool): follow links across the whole domain.
- `--allow-subdomains` (bool): also crawl subdomains.
- `--max-discovery-depth` (int): how many link hops to follow.
- `--wait-for-finish` (int, default `120`): seconds to wait for the crawl, at most `300`.
- `--max-returned-pages` (int, default `25`): pages to return after the crawl settles.

## youtube

```sh
lookwish web youtube https://www.youtube.com/watch?v=dQw4w9WgXcQ
```

Fetches the transcripts of 1 to 10 YouTube videos through `POST /api/youtube-transcribe`.

- `--json`: print one JSON object with each transcript and the summary.

The text output prints each URL, whether it succeeded, the title, the transcript, any error, then a
summary line with the counts and cost.
