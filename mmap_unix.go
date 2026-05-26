// Copyright 2011 Evan Shaw. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin || dragonfly || freebsd || linux || openbsd || solaris || netbsd || aix
// +build darwin dragonfly freebsd linux openbsd solaris netbsd aix

package mmap

func mmap(len int, inprot, inflags, fd uintptr, off int64) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m MMap) flush() error { _ = "STUB: not implemented"; return nil }

func (m MMap) lock() error { _ = "STUB: not implemented"; return nil }

func (m MMap) unlock() error { _ = "STUB: not implemented"; return nil }

func (m MMap) unmap() error { _ = "STUB: not implemented"; return nil }
