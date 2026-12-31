// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestEnsureMacUserTrash(t *testing.T) {
	root := t.TempDir()
	ensureMacUserTrash(root)
	trash := filepath.Join(root, "Users/darwin/.Trash")
	info, err := os.Stat(trash)
	if err != nil {
		t.Fatalf("expected .Trash directory: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("expected .Trash to be a directory")
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Fatalf("expected 0700 perms, got %#o", got)
	}
	var owner [8]byte
	if n, err := unix.Getxattr(trash, "user.idroid.owner", owner[:]); err == nil && n == 8 {
		uid := binary.LittleEndian.Uint32(owner[0:4])
		gid := binary.LittleEndian.Uint32(owner[4:8])
		if uid != 501 || gid != 20 {
			t.Fatalf("expected owner 501:20, got %d:%d", uid, gid)
		}
	}
}
