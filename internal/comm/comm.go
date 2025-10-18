//go:build linux

package comm

import "golang.org/x/sys/unix"

type Comm struct {
	Fd int
}

func (c Comm) Read(b []byte) (int,error){
	return unix.Read(c.Fd,b)
}

func (c Comm) Write(b []byte) (int,error){
	return unix.Write(c.Fd,b)
}