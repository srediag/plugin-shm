package shmipc_go

type Epoller interface {
	Ctl(epfd, op, fd int, event *Event) error
	Wait(epfd int, events []Event, msec int) (int, error)
}

type Event struct {
	Events uint32
	Data   [8]byte
}
