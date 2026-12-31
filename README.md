# go-tailwindcss

Run the official Tailwind CSS v4 standalone CLI as a Go tool, without Node.js.
Go 1.24 or newer is required.

```sh
go get -tool github.com/appkins/go-tailwindcss/v4/cmd/tailwindcss@latest
go tool tailwindcss -i input.css -o output.css --minify
```

Pass any Tailwind CLI arguments through to `go tool tailwindcss`, including
`--watch`. See the [Tailwind CSS documentation](https://tailwindcss.com/docs)
for configuration and CLI usage.

Release tags contain compressed official binaries for Linux and macOS (amd64
and arm64), and Windows (amd64). The tool extracts the binary for the current
platform into the user cache directory on first use (or the temporary directory
if the cache directory cannot be determined). Tagged releases are parentless
commits; the main branch intentionally contains no binaries.

To build or test from a checkout of `main`, first place the appropriate official
standalone CLI binary in `internal/embed/bins/`, compressed with gzip. For
example, on Linux amd64:

```sh
mkdir -p internal/embed/bins
gzip -c tailwindcss-linux-x64 > internal/embed/bins/tailwindcss-linux-x64.gz
go test ./...
go run ./cmd/tailwindcss --help
```

The other filenames are `tailwindcss-linux-arm64.gz`,
`tailwindcss-macos-x64.gz`, `tailwindcss-macos-arm64.gz`, and
`tailwindcss-windows-x64.exe.gz`. These files are ignored by Git on `main`.
