package embed

import _ "embed"

//go:embed bins/tailwindcss-macos-arm64.gz
var binary []byte
