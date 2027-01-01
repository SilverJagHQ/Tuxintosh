// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestImageApplicationsLinkNames(t *testing.T) {
	for _, c := range []struct {
		name, link string
		nested, ok bool
	}{
		{" ", "/Applications", false, true},
		{"Drop here", "/Applications/", false, true},
		{" ", "/Applications", true, false},
		{" ", "/Applications/../etc", false, false},
		{" ", "/etc", false, false},
		{" ", "../Applications", false, false},
	} {
		tree := &imageTree{}
		root := &imageNode{tree: tree, kind: syscall.S_IFDIR, children: map[string]*imageNode{}}
		dir, err := root.add("Example.app", syscall.S_IFDIR, 0755)
		if err != nil {
			t.Fatal(err)
		}
		if !c.nested {
			dir = root
		}
		link, err := dir.add(c.name, syscall.S_IFLNK, 0777)
		if err != nil {
			t.Fatal(err)
		}
		link.link = c.link
		root.dropApplicationsLinks()
		if err := root.validateLinks(); (err == nil) != c.ok {
			t.Errorf("%q -> %q (nested %v): %v", c.name, c.link, c.nested, err)
		}
		if root.children["Example.app"] == nil {
			t.Error("removed the application")
		}
	}
}

func TestDropExtractedApplicationsLinks(t *testing.T) {
	dir := t.TempDir()
	appDir := filepath.Join(dir, "Firefox.app")
	if err := os.MkdirAll(filepath.Join(appDir, "Contents"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/Applications", filepath.Join(dir, " ")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/Applications/", filepath.Join(dir, "Drop here")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc", filepath.Join(dir, "bad")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../Applications", filepath.Join(dir, "rel")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/Applications", filepath.Join(appDir, "Contents", "nested")); err != nil {
		t.Fatal(err)
	}

	if err := dropExtractedApplicationsLinks(dir); err != nil {
		t.Fatal(err)
	}

	for _, removed := range []string{" ", "Drop here"} {
		if _, err := os.Lstat(filepath.Join(dir, removed)); !os.IsNotExist(err) {
			t.Errorf("expected top-level /Applications symlink %q to be removed, err=%v", removed, err)
		}
	}
	for _, kept := range []string{"Firefox.app", "bad", "rel", filepath.Join("Firefox.app", "Contents", "nested")} {
		if _, err := os.Lstat(filepath.Join(dir, kept)); err != nil {
			t.Errorf("expected %q to remain intact, err=%v", kept, err)
		}
	}
}
