// SPDX-License-Identifier: Apache-2.0

package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestTryLockSucceedsOnFreshFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo.gguf.part")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if err := TryLock(f); err != nil {
		t.Fatalf("TryLock on fresh file: %v", err)
	}
}

func TestTryLockFailsWhenHeld(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo.gguf.part")

	// Holder process (simulated via a separate file descriptor — flock is
	// per open-file-description, so two distinct open() calls on the same
	// path behave like two processes for contention purposes).
	holder, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if err := TryLock(holder); err != nil {
		t.Fatalf("holder TryLock: %v", err)
	}

	contender, err := os.OpenFile(path, os.O_RDWR, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer contender.Close()

	err = TryLock(contender)
	if !errors.Is(err, ErrPartLocked) {
		t.Fatalf("contender TryLock err = %v, want ErrPartLocked", err)
	}
}

func TestProbePartLockFree(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo.gguf.part")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	active, known := ProbePartLock(path)
	if !known {
		t.Error("known = false, want true on a regular file")
	}
	if active {
		t.Error("active = true, want false when no one holds the lock")
	}
}

func TestProbePartLockHeld(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo.gguf.part")

	holder, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if err := TryLock(holder); err != nil {
		t.Fatalf("holder TryLock: %v", err)
	}

	active, known := ProbePartLock(path)
	if !known {
		t.Error("known = false, want true")
	}
	if !active {
		t.Error("active = false, want true while holder holds the lock")
	}
}

func TestProbePartLockMissing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "does-not-exist.part")

	active, known := ProbePartLock(path)
	if known {
		t.Error("known = true, want false for missing file")
	}
	if active {
		t.Error("active = true, want false for missing file")
	}
}

func TestUnlockReleasesLock(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo.gguf.part")

	holder, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if err := TryLock(holder); err != nil {
		t.Fatal(err)
	}
	if err := Unlock(holder); err != nil {
		t.Fatalf("Unlock: %v", err)
	}

	active, _ := ProbePartLock(path)
	if active {
		t.Error("lock should have been released")
	}
}
