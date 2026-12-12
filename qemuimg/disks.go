package qemuimg

import (
	"fmt"
	"os/exec"

	"github.com/LightJack05/butze/util"
)

const (
	QemuImageFormatQCOW2 QemuImageFormat = "qcow2"
)

type QemuImageFormat string

func CreateOverlayDisk(path, backingPath string, format, backingFormat QemuImageFormat) error {
	cmd := newQemuImgCommand("create", "-f", string(format), "-b", backingPath, "-F", string(backingFormat), path)
	fmt.Println(cmd.Args)
	util.MatchFd012OnCmd(cmd)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("qemu-img failed (see output above for details): %w", err)
	}
	return nil
}

func CreateDisk(path, size string, format QemuImageFormat) error {
	cmd := newQemuImgCommand("create", "-f", string(format), path, size)
	util.MatchFd012OnCmd(cmd)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("qemu-img failed (see output above for details): %w", err)
	}
	return nil
}

func newQemuImgCommand(args ...string) *exec.Cmd {
	return exec.Command("qemu-img", args...)
}
