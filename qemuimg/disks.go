// Package qemuimg creates disk images with qemu-img.
package qemuimg

import (
	"fmt"
	"os/exec"
	"strconv"

	"github.com/LightJack05/butze/util"
)

// Disk image formats used by butze.
const (
	QemuImageFormatQCOW2 QemuImageFormat = "qcow2"
)

// QemuImageFormat is a disk image format understood by qemu-img.
type QemuImageFormat string

// CreateOverlayDisk creates a disk at path that only stores the changes on top
// of backingPath.
func CreateOverlayDisk(path, backingPath string, format, backingFormat QemuImageFormat, size int) error {
	cmd := newQemuImgCommand("create", "-f", string(format), "-b", backingPath, "-F", string(backingFormat), path, strconv.Itoa(int(size))+"G")
	if err := util.RunCmd(cmd, true, true); err != nil {
		return fmt.Errorf("qemu-img failed (see output above for details): %w", err)
	}
	return nil
}

// CreateDisk creates an empty, thin-provisioned disk of the given size, e.g. "10G".
func CreateDisk(path, size string, format QemuImageFormat) error {
	cmd := newQemuImgCommand("create", "-f", string(format), path, size)
	if err := util.RunCmd(cmd, true, true); err != nil {
		return fmt.Errorf("qemu-img failed (see output above for details): %w", err)
	}
	return nil
}

// newQemuImgCommand returns a qemu-img command with the given arguments.
func newQemuImgCommand(args ...string) *exec.Cmd {
	return exec.Command("qemu-img", args...)
}
