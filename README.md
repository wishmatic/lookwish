# lookwish

Bespoke personal CLI for searching, reading, mapping, and crawling the web. It talks to NanoGPT's
data endpoints, so searches, scrapes, crawls, and transcripts are billed to your NanoGPT account.

## Install

```sh
go install github.com/wishmatic/lookwish/cmd/lookwish@latest
```

## Quick start

```sh
lookwish auth login

lookwish web search "go generics" --provider exa
lookwish web scrape https://example.com
lookwish web scrape --firecrawl https://example.com --format markdown
lookwish web map https://example.com --limit 20
lookwish web crawl https://example.com --limit 5
lookwish web youtube https://www.youtube.com/watch?v=dQw4w9WgXcQ
```

## Documentation

- [Command and credential reference](docs/README.md)
- [Web commands](docs/web.md)

## License

Apache-2.0. See [LICENSE](LICENSE).

This project is not affiliated with or endorsed by NanoGPT, Firecrawl, Linkup, Exa, YouTube, or any
other third party.
