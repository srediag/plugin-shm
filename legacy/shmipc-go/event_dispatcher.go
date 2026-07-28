package shmipc_go

import "os"

type EventConnCallback interface {
	OnEventData(buf []byte, conn EventConn) error
	OnRemoteClose()
	OnLocalClose()
}

type EventConn interface {
	CommitRead(n int)
	SetCallback(cb EventConnCallback) error
	Write(data []byte) error
	Writev(data ...[]byte) error
	Close() error
}

type EventDispatcher interface {
	RunLoop() error
	NewConnection(connFd *os.File) EventConn
	Shutdown() error
	Post(f func())
}
