//go:build !darwin

package system

import "syscall"

func spaceUsed(_ string, st *syscall.Statfs_t) int64 { return statfsUsed(st) }
