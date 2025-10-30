//go:build linux

package eval

import (
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/utkarshm15/zoomstore/internal/store"
	"github.com/utkarshm15/zoomstore/internal/types"
)

var RESP_NIL []byte = []byte("$-1\r\n")

func EvaluateAndRespond(command *types.Command, conn io.ReadWriter) error {
	switch command.Cmd {
	case "PING", "ping":
		return evaluatePing(command.Args, conn)
	case "SET", "set":
		return evaluateSet(command.Args, conn)
	case "GET", "get":
		return evaluateGet(command.Args, conn)
	case "TTL", "ttl":
		return evaluateTtl(command.Args, conn)
	case "EXPIRE", "expire":
		return evaluateExpire(command.Args, conn)
	case "DEL", "del":
		return evaluateDelete(command.Args, conn)
	default:
		return evaluatePing(command.Args, conn)
	}
}

func evaluatePing(args []string, conn io.ReadWriter) error {
	if len(args) >= 2 {
		return errors.New("ERR wrong number of arguments for 'ping' command")
	}

	var b []byte

	if len(args) == 0 {
		b = encode("PONG", true)
	} else {
		b = encode(args[0], false)
	}

	_, err := conn.Write(b)

	return err
}

func encode(val interface{}, isSimple bool) []byte {
	switch v := val.(type) {
	case string:
		if isSimple {
			return []byte(fmt.Sprintf("+%s\r\n", v))
		}
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(v), v))
	case int,int8,int16,int32,int64:
		return []byte(fmt.Sprintf(":%d\r\n", v))
	}
	return nil
}

func RespondError(err error, conn io.ReadWriter) error {
	_, er := conn.Write([]byte(fmt.Sprintf("-%s\r\n", err.Error())))
	return er
}

func evaluateSet(args []string, conn io.ReadWriter) error {
	if len(args) <= 1 {
		return errors.New("ERR wrong number of arguments for 'set' command")
	}

	var b []byte

	if len(args) == 2 {
		store.Put(args[0], args[1], -1)
		b = encode("OK", true)
	} else if len(args) == 4 && (args[2] == "EX" || args[2] == "ex") {
		t, err := strconv.ParseInt(args[3], 10, 64)
		if err != nil {
			return errors.New("invalid value type")
		}
		store.Put(args[0], args[1], t)
		b = encode("OK", true)
	} else {
		return errors.New("invalid value type")
	}

	_, err := conn.Write(b)

	return err
}

func evaluateGet(args []string, conn io.ReadWriter) error {
	if len(args) < 1 || len(args) > 1 {
		return errors.New("ERR wrong number of arguments for 'get' command")
	}

	var b []byte

	val := store.Get(args[0])

	if val == nil {
		b = RESP_NIL
	} else {
		b = encode(val, false)
	}
	_, err := conn.Write(b)

	return err
}

func evaluateTtl(args []string, conn io.ReadWriter) error {
	if len(args) < 1 || len(args) > 1 {
		return errors.New("ERR wrong number of arguments for 'ttl' command")
	}

	var b []byte

	val := store.Ttl(args[0])

	b = encode(val, false)

	_, err := conn.Write(b)

	return err
}

func evaluateDelete(args []string, conn io.ReadWriter) error{
	if len(args) < 1  {
		return errors.New("ERR wrong number of arguments for 'delete' command")
	}

	var b []byte
	deleted :=0
	for _,arg := range args{
		deleted += store.Delete(arg)
	}

	b = encode(deleted, false)

	_, err := conn.Write(b)

	return err
}

func evaluateExpire(args []string, conn io.ReadWriter) error{
	if len(args) < 2 || len(args) > 2  {
		return errors.New("ERR wrong number of arguments for 'expire' command")
	}

	var b []byte
	t,err := strconv.ParseInt(args[1],10,64)
	if err!=nil {
		return err
	}
	val := store.SetExpiry(args[0],t)

	b = encode(val, false)

	_, err = conn.Write(b)

	return err
} 