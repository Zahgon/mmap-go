// Copyright 2011 Evan Shaw. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mmap

import (
	"sync"

	"golang.org/x/sys/windows"
)

// mmap on Windows is a two-step process.
// First, we call CreateFileMapping to get a handle.
// Then, we call MapviewToFile to get an actual pointer into memory.
// Because we want to emulate a POSIX-style mmap, we don't want to expose
// the handle -- only the pointer. We also want to return only a byte slice,
// not a struct, so it's convenient to manipulate.

// We keep this map so that we can get back the original handle from the memory address.

type addrinfo struct {
	file     windows.Handle
	mapview  windows.Handle
	writable bool
}

var handleLock sync.Mutex
var handleMap = map[uintptr]*addrinfo{}

func mmap(len int, prot, flags, hfile uintptr, off int64) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// The maximum size is the area of the file, starting from 0,
// that we wish to allow to be mappable. It is the sum of
// the length the user requested, plus the offset where that length
// is starting from. This does not map the data into memory.

// TODO: Do we need to set some security attributes? It might help portability.

// Actually map a view of the data into memory. The view's size
// is the length the user requested.

func (m MMap) flush() error { _ = "STUB: not implemented"; return nil }

// should be impossible; we would've errored above

func (m MMap) lock() error { _ = "STUB: not implemented"; return nil }

func (m MMap) unlock() error { _ = "STUB: not implemented"; return nil }

func (m MMap) unmap() error { _ = "STUB: not implemented"; return nil }

// Lock the UnmapViewOfFile along with the handleMap deletion.
// As soon as we unmap the view, the OS is free to give the
// same addr to another new map. We don't want another goroutine
// to insert and remove the same addr into handleMap while
// we're trying to remove our old addr/handle pair.

// should be impossible; we would've errored above
