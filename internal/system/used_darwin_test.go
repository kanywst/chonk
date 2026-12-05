package system

import (
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// On APFS statfs reports the container, which also holds the sealed system
// volume; the data volume's own share has to be smaller.
func TestSpaceUsedIsTheVolumesOwn(t *testing.T) {
	dir := t.TempDir()
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		t.Fatal(err)
	}
	var ust unix.Statfs_t
	if err := unix.Statfs(dir, &ust); err != nil {
		t.Fatal(err)
	}
	if fs := unix.ByteSliceToString(ust.Fstypename[:]); fs != "apfs" {
		t.Skipf("%s is on %s, not APFS", dir, fs)
	}
	got, container := spaceUsed(dir, &st), statfsUsed(&st)
	if got <= 0 || got >= container {
		t.Errorf("volume uses %d, container %d", got, container)
	}
	v, err := VolumeOf(dir)
	if err != nil || v.Used >= container {
		t.Errorf("VolumeOf used %d, container %d (%v)", v.Used, container, err)
	}
}
