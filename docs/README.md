# Documentation

`lookwish` is a CLI for searching, reading, mapping, and crawling the web through NanoGPT's data
endpoints.

## Command tree

```text
lookwish
  auth
    login
    logout
    status
  web
    search <query...>
    scrape <url...>
    map <url>
    crawl <url>
    youtube <url...>
  version
```

## Credentials

```sh
lookwish auth login
lookwish auth logout
lookwish auth status
```

- `auth login` prompts for the NanoGPT API key.
- Logging in when a credential is already stored warns first, then replaces it.
- `auth status` reports whether a credential is stored.

Credentials are stored in the OS keyring when it is available, otherwise in `pass` when it is
installed and its store exists, and otherwise in a user-only file. `lookwish auth login` warns before
prompting when the file fallback will be used.

- Keyring service: `lookwish`.
- Keyring user: `nanogpt-api-key`.
- `pass` entry: `lookwish/nanogpt-api-key`, under `PASSWORD_STORE_DIR` or `~/.password-store`.
- File fallback: `os.UserConfigDir()/lookwish/nanogpt_api_key`.

## Version

`lookwish version` prints the version that `go install module@version` embedded. A source build
embeds the latest tag with:

```sh
go build -ldflags \
  "-X github.com/wishmatic/lookwish/internal/version.Version=$(git describe --tags --abbrev=0)" \
  ./cmd/lookwish
```

## Where to look

- [web.md](web.md): search, scrape, map, crawl, and YouTube transcripts.
