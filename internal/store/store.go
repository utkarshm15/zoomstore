package store

import (
	"fmt"
	"time"
)

type object struct {
	value     interface{}
	expiresAt int64
}

var store map[string]*object

func init() {
	store = make(map[string]*object)
}

func NewObject(value interface{}, expiresIn int64) *object{
	var t int64 = -1
	if expiresIn >=0{
		t=time.Now().UnixMilli()+expiresIn
	}
	obj := object{
		value:     value,
		expiresAt: t,
	}	
	return &obj
}

func Put(key string, value interface{}, expiresIn int64){
	obj := NewObject(value,expiresIn)
	store[key]=obj
}

func Get(key string) interface{}{
	obj := store[key]
	if obj != nil { 
		fmt.Println("key :",key,"value: ",obj.value)
		if obj.expiresAt>0 && obj.expiresAt < time.Now().UnixMilli(){
			return nil
		}
		return obj.value
	}
	return nil
}

func Ttl(key string) int64{
	obj := store[key]

	if obj==nil || obj.expiresAt<0{
		return -2
	}

	if obj.expiresAt < time.Now().UnixMilli(){
		return -1
	}

	return int64((obj.expiresAt-time.Now().UnixMilli())/1000)
	
}