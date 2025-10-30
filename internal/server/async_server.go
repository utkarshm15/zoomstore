//go:build linux

package server

import (
	"io"
	"net"
	"strings"
	"time"

	"github.com/utkarshm15/zoomstore/internal/comm"
	"github.com/utkarshm15/zoomstore/internal/eval"
	"github.com/utkarshm15/zoomstore/internal/resp"
	"github.com/utkarshm15/zoomstore/internal/store"
	"github.com/utkarshm15/zoomstore/internal/types"
	"golang.org/x/sys/unix"
)



func RunAsyncServer() error {

	cronFrequency := time.Second

	lastExecutedCronTime := time.Now()

	max_clients := 2000

	events := make([]unix.EpollEvent, max_clients)

	serverFD, err := unix.Socket(unix.AF_INET, unix.O_NONBLOCK|unix.SOCK_STREAM, 0)

	if err != nil {
		return err
	}
	defer unix.Close(serverFD)

	if err := unix.SetNonblock(serverFD,true) ; err!=nil{
		return err
	}

	ip4 := net.ParseIP("127.0.0.1")

	if err := unix.Bind(serverFD,&unix.SockaddrInet4{
		Port: 7689,
		Addr: [4]byte{ip4[0],ip4[1],ip4[2],ip4[3]},
	}) ; err!=nil{
		return err
	}

	if err := unix.Listen(serverFD,max_clients); err!=nil{
		return err
	}

	epollFd,err := unix.EpollCreate1(0)

	if err!=nil {
		return  err
	}

	defer unix.Close(epollFd)

	serverEvent := unix.EpollEvent{
		Fd: int32(serverFD),
		Events: unix.EPOLLIN,
	}

	if err := unix.EpollCtl(epollFd,unix.EPOLL_CTL_ADD,serverFD,&serverEvent); err!=nil{
		return err
	}

	for{

		if time.Now().After(lastExecutedCronTime.Add(cronFrequency)){
			store.ActiveDelete()
			lastExecutedCronTime = time.Now()
		}

		nevents,err := unix.EpollWait(epollFd,events,-1)

		if(err!=nil){
			return err
		}

		for i := range nevents{
			if int(events[i].Fd)==serverFD{
				clientFd,_,err := unix.Accept(serverFD)

				if err!=nil {
					return err
				}

				defer unix.Close(clientFd)

				if err:=unix.SetNonblock(clientFd,true);err!=nil{
					return err
				}

				clientEvent := unix.EpollEvent{
					Fd: int32(clientFd),
					Events: unix.EPOLLIN,
				}

				if err := unix.EpollCtl(epollFd,unix.EPOLL_CTL_ADD,clientFd,&clientEvent); err!=nil{
					return err
				}

			}else{
				comm := comm.Comm{
					Fd: int(events[i].Fd),
				}
				cmd,err := readInput(comm)

				if err!=nil{
					return err
				}

				err = eval.EvaluateAndRespond(cmd,comm)

				if err!=nil{
					eval.RespondError(err,comm)
				}
			}
		}
	}

}

func readInput(conn io.ReadWriter) (*types.Command,error){
	buff := make([]byte,512)
		n,err := conn.Read(buff)
		

		if err!=nil {
			return nil,err
		}

		value,err := resp.DecodeToArray(buff[:n])

		if err!=nil{
			return nil,err
		}


		command := types.Command{
			Cmd: strings.ToUpper(value[0]),
			Args: value[1:],
		}

		return &command,nil
}