//go:build !linux

package openaivideo

import (
	"bytes"
	"os/exec"
)

// Keep media in memory even on platforms with no memfd support.
// Non-seekable input may require faststart MP4 on these systems.
func audioInput(cmd *exec.Cmd, data []byte) (string, func(), error) {
	cmd.Stdin = bytes.NewReader(data)
	return "pipe:0", func() {}, nil
}
