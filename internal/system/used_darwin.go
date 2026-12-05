package system

import (
	"encoding/binary"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

// spaceUsed asks getattrlist(2) for ATTR_VOL_SPACEUSED, the space the volume
// holding path uses itself, which on APFS is not the container's. Any error
// falls back to statfs.
func spaceUsed(path string, st *syscall.Statfs_t) int64 {
	p, err := unix.BytePtrFromString(path)
	if err != nil {
		return statfsUsed(st)
	}
	al := unix.Attrlist{Bitmapcount: unix.ATTR_BIT_MAP_COUNT, Volattr: unix.ATTR_VOL_INFO | unix.ATTR_VOL_SPACEUSED}
	// A u_int32_t length, then the off_t.
	var buf [12]byte
	// x/sys has no exported wrapper for getattrlist; the walk calls
	// getattrlistbulk the same way.
	//nolint:gosec,staticcheck // G103: raw pointers live for the call; SA1019: see above
	_, _, errno := unix.Syscall6(unix.SYS_GETATTRLIST, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&al)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0)
	if errno != 0 || binary.LittleEndian.Uint32(buf[:4]) < uint32(len(buf)) {
		return statfsUsed(st)
	}
	return int64(binary.LittleEndian.Uint64(buf[4:])) //nolint:gosec // an off_t
}
