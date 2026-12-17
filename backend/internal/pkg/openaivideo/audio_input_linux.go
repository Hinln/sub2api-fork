package openaivideo

import (
	"io"
	"os"
	"os/exec"

	"golang.org/x/sys/unix"
)

// fd: reads standard input as a seekable file, including MP4 files where
// the moov box follows the media. No temporary pathname or file: access.
func audioInput(cmd *exec.Cmd, data []byte) (string, func(), error) {
	fd, err := unix.MemfdCreate("video-audio", unix.MFD_CLOEXEC|unix.MFD_ALLOW_SEALING)
	if err != nil {
		return "", nil, err
	}
	file := os.NewFile(uintptr(fd), "video-audio")
	cleanup := func() { _ = file.Close() }
	if _, err = file.Write(data); err != nil {
		cleanup()
		return "", nil, err
	}
	if _, err = unix.FcntlInt(file.Fd(), unix.F_ADD_SEALS, unix.F_SEAL_WRITE|unix.F_SEAL_GROW|unix.F_SEAL_SHRINK|unix.F_SEAL_SEAL); err != nil {
		cleanup()
		return "", nil, err
	}
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		cleanup()
		return "", nil, err
	}
	cmd.Stdin = file
	return "fd:", cleanup, nil
}
