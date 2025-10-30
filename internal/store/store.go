package store

import (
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
		t=time.Now().UnixMilli()+expiresIn*1000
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
		if obj.expiresAt>0 && obj.expiresAt < time.Now().UnixMilli(){
			delete(store,key)
			return nil
		}
		return obj.value
	}
	return nil
}

func Delete(key string) int{
	_,ok := store[key]
	if ok { 
		delete(store,key)
		return 1
	}
	return 0
}

func SetExpiry(key string, expiresIn int64) int{
	obj,ok := store[key]
	if !ok { 
		return 0
	}
	obj.expiresAt = time.Now().UnixMilli() + expiresIn*1000
	return 1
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

func ActiveDelete(){
	for{
		deleteCount := 0
		count :=0
		for k,v:=range store{
			if v.expiresAt>-1{
				count+=1
				if v.expiresAt <= time.Now().UnixMilli(){
					delete(store,k)
					deleteCount+=1
				}
			}
			if count==20{
				break
			}
		}
		if (float32(deleteCount)/float32(20.0)) < 0.25{
			break
		} 
	}
}