# Contributing

## Layout

| Path                | What                                           |
|---------------------|------------------------------------------------|
| `main.go`           | Server: slot tracking, JSON API, static files  |
| `public/index.html` | The whole page: styles, SVG art, script        |
| `build.sh`          | Cross-compiles release binaries into `dist/`   |
| `docs/`             | API, architecture, configuration, deployment   |

There are no dependencies beyond the Go standard library, and the page uses no build step or framework. Keep it that way.

## Develop

```sh
go run .
```

`public/` is embedded at compile time, so restart `go run .` after editing the page.

To try several screens on one machine, open `http://localhost:8080/` in two or more browser windows side by side and give each a number.

Before sending a change:

```sh
gofmt -l .
go vet ./...
./build.sh
```

## Changes that need care

- **Timing.** Anything the screens must agree on (flight path, gallop, flapping) must be a function of the shared clock `now()`, never of frame count or `Date.now()`.
- **Seams.** Shapes that cross from one screen to the next must depend on the position along the row (`chainX`), not on the local screen.
- **API.** The page and server ship together, but keep [docs/api.md](docs/api.md) in sync when an endpoint changes.

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org/): `feat(web): ...`, `feat(server): ...`, `fix: ...`, `docs: ...`, `build: ...`.

## Releases

1. Update [CHANGELOG.md](CHANGELOG.md).
2. Commit as `chore(release): vX.Y.Z` and tag it: `git tag -a vX.Y.Z -m vX.Y.Z`.
3. Run `./build.sh` and attach the files in `dist/` to the release.
