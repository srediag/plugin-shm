//go:build linux && !arm64
// +build linux,!arm64

/*
 * Copyright 2025 SREDiag Authors
 * ... (licença igual)
 */

package transport

import (
	"syscall"
	"unsafe"

	"github.com/srediag/plugin-shm/pkg/transport"
)

// epollModeET is the edge-triggered mode constant.
const epollModeET = -syscall.EPOLLET

type epollEvent struct {
	events uint32
	data   [8]byte
}

type epollerImpl struct{}

func NewEpoller() transport.Epoller {
	return &epollerImpl{}
}

func (e *epollerImpl) Ctl(epfd, op, fd int, event *transport.Event) error {
	ev := epollEvent{events: event.Events, data: event.Data}
	_, _, errCode := syscall.RawSyscall6(syscall.SYS_EPOLL_CTL, uintptr(epfd), uintptr(op), uintptr(fd), uintptr(unsafe.Pointer(&ev)), 0, 0)
	if errCode != 0 {
		return errCode
	}
	return nil
}

func (e *epollerImpl) Wait(epfd int, events []transport.Event, msec int) (int, error) {
	evs := make([]epollEvent, len(events))
	n, _, errNo := syscall.Syscall6(syscall.SYS_EPOLL_WAIT, uintptr(epfd), uintptr(unsafe.Pointer(&evs[0])), uintptr(len(evs)), uintptr(msec), 0, 0)
	if errNo != 0 {
		return 0, errNo
	}
	for i := 0; i < int(n); i++ {
		events[i].Events = evs[i].events
		events[i].Data = evs[i].data
	}
	return int(n), nil
}
