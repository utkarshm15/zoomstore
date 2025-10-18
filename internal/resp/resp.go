package resp

import (
	"errors"
	"fmt"
	"io"

	"github.com/utkarshm15/zoomstore/internal/types"
)

func Decode(buff []byte) (interface{}, int, error) {
	if len(buff) == 0 {
		return nil, 0, errors.New("no data")
	}

	val,_ := decodeOne(buff)

	return val,0,nil
}

func DecodeToArray(buff []byte) ([]string,error){
	val,_,err := Decode(buff)

	if err!=nil{
		return nil,err
	}

	v := val.([]interface{})
	res := make([]string,len(v))

	for i := range v{
		res[i] = v[i].(string)
	} 
	return  res,nil
}

func decodeOne(buff []byte) (interface{}, int) {
	ch := buff[0]

	switch ch{
		case '+' :
			return readSimpleString(buff)
		case '-' :
			return  readError(buff)
		case ':' :
			return readInt64(buff)
		case '$' :
			return readBulkString(buff)
		case '*' :
			return readArray(buff)
	}
	return nil,0
}

func readLength(buff []byte) (int, int) {
	pos := 0
	len := 0
	for pos = range buff {
		d := buff[pos]

		if !(d >= '0' && d <= '9') {
			return len, pos + 2
		}

		len = len*10 + int(d-'0')
	}
	return 0, 0
}

func readSimpleString(buff []byte) (string, int) {
	pos := 1

	for ; buff[pos] != '\r'; pos++ {
	}

	return string(buff[1:pos]), pos + 2
}

func readError(buff []byte) (string, int) {
	return readSimpleString(buff)
}

func readInt64(buff []byte) (int64, int) {
	pos := 1
	var n int64 = 0
	for ; buff[pos] != '\r'; pos++ {
		n = n*10 + int64(buff[pos]-'0')
	}
	return n, pos + 2
}

func readBulkString(buff []byte) (string, int) {
	pos := 1
	len, del := readLength(buff[pos:])
	pos += del

	return string(buff[pos : pos+len]), pos + len + 2
}

func readArray(buff []byte) ([]interface{}, int) {
	pos := 1

	len, del := readLength(buff[pos:])
	pos += del

	res := make([]interface{}, len)

	for i := range res {
		val, d := decodeOne(buff[pos:])
		res[i] = val
		pos += d
	}

	return res, pos

}


func EvaluateAndRespond(command *types.Command, conn io.ReadWriter) error{
	switch command.Cmd{
	case "PING" :
		return evaluatePing(command.Args,conn)
	default :
		return evaluatePing(command.Args,conn)
	}
}

func evaluatePing(args []string,conn io.ReadWriter) error{
	if len(args) >=2{
		return errors.New("ERR wrong number of arguments for 'ping' command")
	}
	
	var b []byte
	
	if len(args)==0{
		b = encode("PONG",true)
	}else{
		b = encode(args[0],false)
	}

	_,err := conn.Write(b)

	return  err
}

func encode(val interface{}, isSimple bool) []byte{
	switch v := val.(type){
	case string :
		if isSimple{
			return []byte(fmt.Sprintf("+%s\r\n",v))		
		}
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n",len(v),v))
	}
	return nil
}

func RespondError(err error,conn io.ReadWriter) error{
	_,er := conn.Write([]byte(fmt.Sprintf("-%s\r\n",err.Error())))
	return  er
}