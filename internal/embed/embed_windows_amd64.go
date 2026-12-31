package embed

import _ "embed"

//go:embed bins/tailwindcss-windows-x64.exe.gz
var binary []byte
