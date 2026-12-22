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
	if err := util.RunCmd(cmd, true, true); err != nil {
		return fmt.Errorf("qemu-img failed (see output above for details): %w", err)
	}
	return nil
}

func CreateDisk(path, size string, format QemuImageFormat) error {
	cmd := newQemuImgCommand("create", "-f", string(format), path, size)
	if err := util.RunCmd(cmd, true, true); err != nil {
		return fmt.Errorf("qemu-img failed (see output above for details): %w", err)
	}
	return nil
}

func newQemuImgCommand(args ...string) *exec.Cmd {
	return exec.Command("qemu-img", args...)
}
