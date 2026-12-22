package machine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ParseDirMount parses a directory mount spec of the form
// <host-path>:<vm-path>[:ro|rw]. Mounts are read-only unless 'rw' is given.
// Relative host paths are resolved against the current working directory.
func ParseDirMount(spec string) (VMDirectoryMount, error) {
	parts := strings.Split(spec, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return VMDirectoryMount{}, fmt.Errorf("invalid mount %q: expected format <host-path>:<vm-path>[:ro|rw]", spec)
	}

	mount := VMDirectoryMount{ReadOnly: true}
	if len(parts) == 3 {
		switch parts[2] {
		case "ro":
		case "rw":
			mount.ReadOnly = false
		default:
			return VMDirectoryMount{}, fmt.Errorf("invalid mount %q: mode must be one of 'ro', 'rw'; got %q", spec, parts[2])
		}
	}

	if parts[0] == "" {
		return VMDirectoryMount{}, fmt.Errorf("invalid mount %q: host path must not be empty", spec)
	}
	source, err := filepath.Abs(parts[0])
	if err != nil {
		return VMDirectoryMount{}, fmt.Errorf("invalid mount %q: unable to resolve host path: %w", spec, err)
	}
	info, err := os.Stat(source)
	if err != nil {
		return VMDirectoryMount{}, fmt.Errorf("invalid mount %q: %w", spec, err)
	}
	if !info.IsDir() {
		return VMDirectoryMount{}, fmt.Errorf("invalid mount %q: host path %q is not a directory", spec, source)
	}
	mount.SourcePath = source

	dest := parts[1]
	if !filepath.IsAbs(dest) {
		return VMDirectoryMount{}, fmt.Errorf("invalid mount %q: vm path must be absolute", spec)
	}
	dest = filepath.Clean(dest)
	if dest == "/" {
		return VMDirectoryMount{}, fmt.Errorf("invalid mount %q: vm path must not be '/'", spec)
	}
	if strings.ContainsFunc(dest, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return VMDirectoryMount{}, fmt.Errorf("invalid mount %q: vm path must not contain control characters", spec)
	}
	mount.DestinationPath = dest

	return mount, nil
}

// ParseDirMounts parses a list of mount specs (see ParseDirMount) and rejects
// specs that mount onto the same vm path.
func ParseDirMounts(specs []string) ([]VMDirectoryMount, error) {
	mounts := make([]VMDirectoryMount, 0, len(specs))
	seen := make(map[string]string, len(specs))
	labels := make(map[string]string, len(specs))
	for _, spec := range specs {
		mount, err := ParseDirMount(spec)
		if err != nil {
			return nil, err
		}
		if other, ok := seen[mount.DestinationPath]; ok {
			return nil, fmt.Errorf("mounts %q and %q both target vm path %q", other, spec, mount.DestinationPath)
		}
		seen[mount.DestinationPath] = spec
		label := mount.GetLabel()
		if other, ok := labels[label]; ok {
			return nil, fmt.Errorf("mounts %q and %q produce the same mount label %q", other, spec, label)
		}
		labels[label] = spec
		mounts = append(mounts, mount)
	}
	return mounts, nil
}
