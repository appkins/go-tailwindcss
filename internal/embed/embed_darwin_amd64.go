package embed

import _ "embed"

//go:embed bins/tailwindcss-macos-x64.gz
var binary []byte
