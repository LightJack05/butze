package machine

import "os"

// IDMapEntry maps Count IDs starting at Start inside virtiofsd's user namespace
// (as seen by the guest) to host IDs starting at Target.
type IDMapEntry struct {
	Start  uint32
	Target uint32
	Count  uint32
}

// IDMap is the user namespace mapping passed to virtiofsd via libvirt's <idmap>.
type IDMap struct {
	UID []IDMapEntry
	GID []IDMapEntry
}

// BuildMountIDMap maps the current host user and group to guestUID:guestGID,
// so files of the host user show up as owned by that guest user.
//
// This is intentionally the only mapping. Mounts are meant for things like
// secrets and git repositories, and must never create files on the host owned
// by anyone but the invoking user: such files would be a security risk and
// could not be edited or deleted by a user without root on the host.
//
// Consequences, as seen from the guest:
//   - guestUID:guestGID can create files; they are owned by the host user.
//   - Guest root can create files too: virtiofsd performs root's requests with
//     its own credentials, so they are also owned by the host user.
//   - Any other uid or gid (e.g. a guest user whose primary group is not
//     guestGID) fails to create files with EINVAL, as it has no host mapping.
//   - Files owned by other host users show up as nobody (65534).
func BuildMountIDMap(guestUID, guestGID uint32) *IDMap {
	return &IDMap{
		UID: []IDMapEntry{{Start: guestUID, Target: uint32(os.Getuid()), Count: 1}},
		GID: []IDMapEntry{{Start: guestGID, Target: uint32(os.Getgid()), Count: 1}},
	}
}
