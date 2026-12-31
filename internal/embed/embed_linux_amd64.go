package embed

import _ "embed"

//go:embed bins/tailwindcss-linux-x64.gz
var binary []byte
