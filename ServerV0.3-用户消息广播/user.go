package main

import "net"

// 用户 = 用户信息 + 消息管道 + 网络连接
type User struct {
	Name string
	Addr string
	//给用户发送消息的管道，每个用户在创建时都有自己的管道，因为在构造时创建了自己的go程
	C chan string
	//用户的真实的tcp连接对象，用于读写用户数据，用户关闭时，需要将此tcp对象关闭
	Conn net.Conn
}

func NewUser(conn net.Conn) *User {
	userAddr := conn.RemoteAddr().String()

	user := &User{
		Name: userAddr,
		Addr: userAddr,
		C:    make(chan string),
		Conn: conn,
	}

	// 每次newUser的时候都为user启动一个监听user的goroutine
	go user.ListenUserMsg()

	return user
}

// 所以发给用户的消息，都推到用户的管道C
func (user *User) ListenUserMsg() {
	for {
		msg := <-user.C
		_, err := user.Conn.Write([]byte(msg + "\r\n"))
		if err != nil {

		}
	}
}
