# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [0.9.0] - 2026-12-04

### Changed
- `goophy configure opencode` turns on reasoning for each model the gateway
  lists reasoning efforts for, and gives opencode exactly those efforts to
  pick from. Before, a model got reasoning only when it took all of
  opencode's own low, medium and high, so nhn-coder had none. Efforts set by
  hand in the model's `variants` are kept. Rerun `goophy configure opencode`
  to get it.

## [0.8.1] - 2026-12-04

### Fixed
- A request the client cancels is no longer logged as `http: proxy error:
  context canceled`. pi cancels its model-list fetches when it starts a newer
  one, which filled the log. An upstream that cannot be reached is still
  logged and answered with 502.

## [0.8.0] - 2026-12-04

### Changed
- An `API_ENDPOINT` without a scheme now means `https://` unless the host is
  loopback (`localhost`, `*.localhost`, `127.0.0.1`, `[::1]`), which keeps
  `http://`. Before, every such endpoint got `http://`, so `ai.nhn.no` was
  called on port 80 and every request timed out. A plain-HTTP upstream on
  another host, such as an Ollama on the LAN or `host.docker.internal`, now
  needs `http://` written out.

### Fixed
- The Docker image reports its release version (`0.8.0`) instead of the
  changelog's version with `-dev`, and the `latest` tag moves only with a
  stable release. Pushes to `main` were tagged `latest` too, and are now
  tagged `main`.

## [0.7.0] - 2026-12-04

### Changed
- The pi extension turns on thinking for each model the gateway lists
  reasoning efforts for, and pi offers only those efforts: a level the model
  does not take moves to the nearest one it does. Thinking was off for every
  model before, because some refuse "high". A model whose list names none of
  pi's levels keeps thinking off. pi's "off" sends no effort, so a model that
  thinks by default still does. Rerun `goophy configure pi` to get it.

## [0.6.0] - 2026-11-29

### Added
- `goophy configure` and the pi extension read the gateway's model list in
  models.dev's shape (`/api/models-dev/api.json`, forwarded by goophy with
  the login), so opencode learns each model's name, context and output limits,
  tool calling, reasoning (only where every effort opencode offers is
  accepted) and image input, and pi its limits and image input,
  without anyone typing them in. Settings already in the client's config are
  kept, and a capability the gateway has not probed yet is not claimed.
  Upstreams without the list, or an `API_KEY` that is not a login, fall back
  to `/v1/models` as before.

## [0.5.0] - 2026-11-22

### Changed
- `goophy serve` proxies to the gateway you are logged in to
  (`https://ai.nhn.no` by default) unless `API_ENDPOINT` names another
  upstream; it no longer falls back to a local Ollama at
  `http://localhost:11434`. `API_KEY` without `API_ENDPOINT` goes to the
  gateway of your login, or to `https://ai.nhn.no` without one. With none of
  a login, `API_ENDPOINT`, `API_KEY` or `OLLAMA_ENDPOINT` it tells you to run
  `goophy login`. The Docker image still targets Ollama through its
  `OLLAMA_ENDPOINT`. An unreadable stored login is now reported as such
  instead of as "not logged in".
- The dashboard is no longer a preview and is on by default in a terminal.
  `--no-tui`, `--tui=false` or `GOOPHY_TUI=false` (also `0`, `no`, `off`)
  prints logs instead; a `--tui` flag wins over `GOOPHY_TUI`. Without an
  interactive terminal (a service, piped output, `docker run` without `-t`)
  goophy prints logs as before.
- When `API_ENDPOINT`, `API_KEY` or `OLLAMA_ENDPOINT` (from the environment,
  a `.env` file or a flag) overrides your goophy login, the dashboard's
  status bar says so for as long as it runs, and the warning names the
  upstream used instead. A forgotten `.env` silently sent requests to another
  gateway.

## [0.4.1] - 2026-11-20

### Changed
- The dashboard (`goophy serve --tui`, preview) is reworked into a fixed frame
  of bordered panels sized to the terminal, so the layout no longer reflows as
  data arrives. Tables drop trailing columns on narrow terminals, and the first
  tab is now called **Overview**.

### Security
- Request paths, model names and upstream error bodies can no longer forge log
  lines or send escape sequences to the terminal or the dashboard: control
  characters are escaped in the log and in the fields the dashboard shows.
- Request bodies goophy reads into memory are limited to 128 MiB (413 beyond
  that); upstream error bodies are inspected up to 1 MiB and logged up to
  2 KiB, and still reach the client whole.
- The dashboard tracks at most 500 distinct models and clients (later ones
  count as `(other)`), and the gateway's refused-request log dedup is bounded.
- The server times out slow request headers (30s) and idle connections (2m).
  Long streamed responses are not cut off.
- `golang.org/x/text` 0.3.8 → 0.44.0.

## [0.4.0] - 2026-11-20

### Added
- `goophy configure [opencode|pi]` points opencode and pi at the local goophy
  with `nhn-coder` as the default model (`--model`, `--port`).
  - opencode: goophy becomes the only enabled provider, so cloud providers are
    ignored even with keys in `auth.json`; update checks and session sharing
    to opencode.ai are turned off.
  - pi: a provider extension lists goophy's models each time pi starts;
    install telemetry and analytics are turned off.
  - Existing settings are kept and the file from before goophy first changed
    it is saved as `.bak`. The report shows each setting set and the value it
    replaces, and warns about other user-level configs that override them.
    `--dry-run` shows the changes without writing.
  - `--print` writes nothing and prints the settings to enter by hand. It is
    suggested when a client is not found on `PATH` or in the usual install
    directories on macOS and Linux.

## [0.3.1] - 2026-11-13

### Fixed
- `GET /api/models` and `POST /api/chat/completions`, the paths clients
  configured for Open WebUI use, now reach the OpenAI API (`/v1/...`) of other
  upstreams. Through the NHN gateway, `/api/models` reached the gateway's web
  app instead and failed with `401 not logged in`.
- After a `401` from the gateway, goophy asks the gateway whether the login is
  still valid before telling you to run `goophy login`. A valid login refused by
  one endpoint is now logged as such (once per endpoint), instead of
  "The gateway refused your goophy login".

## [0.3.0] - 2026-11-13

### Added
- `goophy login` signs in to the NHN LLM gateway (or the one named by
  `--gateway` / `GOOPHY_GATEWAY`) through the
  browser and stores a personal token in the user config directory
  (`~/Library/Application Support/goophy` on macOS, `~/.config/goophy` on
  Linux, `%LocalAppData%\goophy` on Windows). Without a browser (over SSH, or with `--no-browser`) it prints a link
  to open anywhere and asks for the code that page shows.
- `goophy logout` revokes that token on the gateway and forgets it.
- `goophy usage [--days N]` shows the gateway usage of the logged-in user.
- `goophy serve` proxies to the gateway with the login when no `API_ENDPOINT`
  and no `API_KEY` are given. Once logged in, a plain `goophy serve` therefore
  no longer goes to a local Ollama: set `API_ENDPOINT=http://localhost:11434`
  for that. It refuses to share the login on a non-loopback address
  (`--listen-all`), and refuses an expired login.
- A running `goophy serve` follows `goophy login` and `goophy logout` from
  other shells. Before, a new login revoked the token serve was using and
  every request failed until serve was restarted. While logged out or expired
  it answers `401` with a message saying to run `goophy login`.
- goophy no longer trusts the expiry stored at login: the gateway extends a
  login as it is used (7 days unused, 30 days at most), so the stored date
  goes stale. `serve` asks the gateway about a login past its stored expiry
  and stores the new one, and logs what to do when the gateway answers `401`.
- `GOOPHY_ALLOWED_ORIGINS`: web origins that may call goophy while it adds a
  key.
- Preview: an interactive dashboard for `goophy serve`, opt-in with `--tui` or
  `GOOPHY_TUI=true` (default output is unchanged): live session stats
  (requests, errors, tokens, tok/s), token usage over time and per client
  (including prompt-cache hits), a request inspector, per-model usage
  (including embedding and rerank models) and a filterable log view. Without
  an interactive terminal it falls back to the plain log output. In dashboard
  mode goophy asks OpenAI-compatible upstreams for streamed token usage
  (`stream_options.include_usage`) when the client doesn't set it.
- Homebrew install for macOS and Linux:
  `brew install norskhelsenett/tap/goophy`. Each stable release publishes a
  cask to `NorskHelsenett/homebrew-tap`; `-rc` prereleases don't. On a Homebrew
  install, `goophy update` and the update check point to `brew upgrade goophy`
  instead of replacing the binary.

### Security
- While goophy adds a key (`API_KEY` or the login), it no longer answers any
  web page with `Access-Control-Allow-Origin: *`: pages could spend the key
  through `127.0.0.1` and read the answers. Browser requests are served only
  from `localhost` pages and `GOOPHY_ALLOWED_ORIGINS`, and on a loopback
  address only `localhost`-style `Host` names (and `host.docker.internal`) are
  answered, which blocks DNS rebinding. Without a key nothing changes.
- On Windows the login is stored in `%LocalAppData%` instead of the roaming
  `%AppData%`, so the token no longer follows the profile to other PCs or a
  file share. A login from rc.1/rc.2 is moved over on first use.

### Changed
- `goophy serve` warns when `API_ENDPOINT`, `OLLAMA_ENDPOINT` or `API_KEY`
  (environment, `.env` or flag) override a stored login, naming them: a
  forgotten `.env` with an old key otherwise gets every request refused.
- The updater only moves forward: it never offers an older version. A
  prerelease build (e.g. `0.3.0-rc.1`) follows prereleases too, and gets the
  stable release once it is out; stable builds still only see stable releases.
- Logs and help say "goophy proxy" rather than "Ollama proxy": goophy also
  fronts vLLM, Open WebUI and the gateway.
- Prerelease tags (e.g. `v0.3.0-rc.1`) are published as GitHub prereleases and
  do not move the container image's `latest` tag, so previews are not
  picked up by the self-updater or `:latest`.

### Fixed
- When an env file (`.env` or `--env-file`) sets a variable more than once,
  the last assignment now wins, as in a shell, docker compose and other
  dotenv loaders. goophy used the first one, so e.g. an old `API_KEY` near
  the top of `.env` silently beat the one below it. Variables already set in
  the environment still take precedence over the file.

## [0.2.4] - 2026-11-11

### Added
- Requests to the upstream now identify goophy in their `User-Agent`. Proxied
  requests keep the calling client's agent after it
  (e.g. `goophy/0.2.4 pi/1.2.0`), so upstream logs show which agent made each
  call. Goophy's own requests (upstream detection, auto-pull) send just
  `goophy/<version>` instead of Go's default `Go-http-client/1.1`.

## [0.2.3] - 2026-11-04

### Fixed
- `goophy update` now works on macOS and on x86_64 Linux/Windows. The updater
  looked for asset names containing `macos`/`amd64`, but releases are named
  `Darwin`/`x86_64`, so the update check failed with "no compatible binary
  found". Releases now also ship legacy-named archives
  (e.g. `goophy_legacy_macos_arm64.tar.gz`) so older binaries can update to this one.
- Startup only fails on auth when *every* upstream probe is rejected with
  401/403, not when any single one is (e.g. vLLM with `--api-key` answers
  `/health` openly).
- Upstream detection is retried on incoming requests (at most every 30s) while
  the upstream is unreachable, so routing and auto-pull adapt once it comes up.
- Detection requires JSON bodies with the expected keys, so catch-all HTML hosts
  are no longer misclassified.
- A base path ending in `/v1` or `/api` is treated as the OpenAI prefix and
  stripped before probing (no more `/api/api/config`).
- Model names are normalized on bare `/chat/completions` and `/completions`.
- Auto-pull is disabled for Open WebUI, which only exposes
  `/ollama/api/pull`.

### Changed
- Built with Go 1.27; `go-github` upgraded from v50 to v92, which drops several
  indirect dependencies.

## [0.2.2] - 2026-07-04

### Added
- Automatic upstream detection: goophy probes the endpoint at startup and
  identifies whether it's Ollama, vLLM, Open WebUI, or a generic
  OpenAI-compatible server, then adapts its behavior (e.g. auto-pull is only
  attempted against Ollama-style upstreams).
- OpenAI-style path routing: a client can point at goophy with a bare host and
  send `/chat/completions`, `/completions`, `/embeddings`, `/rerank`, or
  `/models`; goophy rewrites the path to the prefix the detected upstream expects
  (`/v1` for vLLM/Ollama/OpenAI, `/api` for Open WebUI).

### Changed
- Bumped dependencies (`github.com/cloudflare/circl`, `golang.org/x/crypto`,
  `golang.org/x/sys`).
- Hardened the auto-updater, fixed the multi-arch Docker build, and added a
  `golangci-lint` configuration.

### Fixed
- An unidentified upstream (e.g. Ollama not yet running when goophy starts) no
  longer disables path routing: bare OpenAI paths still route to `/v1`, so
  `POST /chat/completions` reaches Ollama instead of 404ing.
- OpenAI path routing is now anchored: a shared suffix no longer misroutes
  Ollama-native paths such as `/api/embeddings`, and client `/ollama/...`
  prefixes are preserved.
- Upstream detection honors a base path in `API_ENDPOINT` (e.g.
  `http://gateway/ollama`), probing under it instead of the host root.
- Startup now fails fast when the upstream is reachable but rejects every probe
  with 401/403, surfacing a wrong or missing `API_KEY` immediately instead of
  letting every proxied request fail later.
- A partial request-body read no longer forwards a stale `Content-Length`, which
  the transport rejected as a length/body mismatch.
- Redirect logging is now gated by verbose mode, matching the rest of the
  transport logging.

## [0.2.1] - 2026-06-09

### Added
- `serve` now accepts `--port`, `--api-endpoint`, and `--api-key` flags in
  addition to the existing `--host`. Every option supports both a `--flag` and
  its environment variable, with the flag taking precedence.
- Flags and `--env-file` may be placed before or after the command, in either
  `--flag value` or `--flag=value` form (e.g. both `goophy serve --env-file f`
  and `goophy --env-file f serve` work).

### Changed
- The upstream endpoint is now configured via `API_ENDPOINT` / `--api-endpoint`,
  reflecting that goophy proxies OpenAI-compatible endpoints and not only
  Ollama. `OLLAMA_ENDPOINT` / `--ollama-endpoint` continue to work as deprecated
  aliases (with a warning) and may be removed in a future release.

## [0.2.0] - 2026-06-01

### Added
- Configurable bind interface via `HOST` / `--host` (with `--listen-all` as a
  shorthand). The proxy binds to localhost by default; set `0.0.0.0` to accept
  external connections.
- The running version is now shown in the `serve` startup banner and in
  `--version` output. When the binary is not a tagged release build, the
  version is derived from this changelog so local and container builds report a
  meaningful version instead of `dev`.
- Graceful shutdown: the server drains in-flight requests on `SIGINT`/`SIGTERM`.

### Changed
- Modernized the reverse proxy for Go 1.26 and refactored it for clarity
  (shared path lists, small focused helpers, less duplication).
- Bumped dependencies (`golang.org/x/crypto`, `golang.org/x/sys`,
  `github.com/ProtonMail/go-crypto`).

### Fixed
- Data race on the shared transport's original-path field (now carried through
  the request context).
- Request bodies were forwarded with chunked encoding, which upstreams that only
  read `Content-Length` saw as empty; bodies are now sent with explicit length.

## [0.1.7] - 2025-09-05

- Last tagged release prior to the 0.2.0 refactor. See the GitHub releases page
  for details of earlier versions.
