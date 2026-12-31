package embed

import _ "embed"

//go:embed bins/tailwindcss-linux-arm64.gz
var binary []byte
