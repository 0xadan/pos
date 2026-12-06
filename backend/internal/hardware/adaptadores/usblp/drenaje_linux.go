//go:build linux

package usblp

import (
	"errors"
	"os"
	"syscall"
	"time"
	"unsafe"
)

// pollFd es struct pollfd de <poll.h>.
type pollFd struct {
	fd      int32
	events  int16
	revents int16
}

const (
	pollOut = 0x4
	pollErr = 0x8
	pollHup = 0x10
)

var errDispositivo = errors.New("el dispositivo informó un error")

// drenar espera, hasta plazo, que el dispositivo acepte escritura otra vez
// (en usblp: que terminó la última transferencia). Usa ppoll directo porque
// el poller de Go solo espera después de un EAGAIN.
func drenar(f *os.File, plazo time.Time) error {
	rc, err := f.SyscallConn()
	if err != nil {
		return err
	}
	var errPoll error
	if err := rc.Control(func(fd uintptr) { errPoll = esperarEscritura(fd, plazo) }); err != nil {
		return err
	}
	return errPoll
}

func esperarEscritura(fd uintptr, plazo time.Time) error {
	for {
		resto := time.Until(plazo)
		if resto <= 0 {
			return os.ErrDeadlineExceeded
		}
		ts := syscall.NsecToTimespec(int64(resto))
		p := pollFd{fd: int32(fd), events: pollOut}
		n, _, e := syscall.Syscall6(syscall.SYS_PPOLL, uintptr(unsafe.Pointer(&p)), 1,
			uintptr(unsafe.Pointer(&ts)), 0, 0, 0)
		switch {
		case e == syscall.EINTR:
			continue
		case e != 0:
			return e
		case n == 0:
			return os.ErrDeadlineExceeded
		case p.revents&(pollErr|pollHup) != 0:
			return errDispositivo
		case p.revents&pollOut != 0:
			return nil
		}
	}
}
