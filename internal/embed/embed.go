package embed

import (
	"fmt"
	"runtime"
)

func Binary() ([]byte, error) {
	if len(binary) == 0 {
		return nil, fmt.Errorf("unsupported platform %s/%s; supported platforms: linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64", runtime.GOOS, runtime.GOARCH)
	}
	return binary, nil
}
