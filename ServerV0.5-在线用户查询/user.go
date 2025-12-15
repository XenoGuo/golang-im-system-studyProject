package main

import (
	"net"
)

// 用户 = 用户信息 + 消息管道 + 网络连接
type User struct {
	Name string
	Addr string
	//给用户发送消息的管道，每个用户在创建时都有自己的管道，因为在构造时创建了自己的go程
	C chan string
	//用户的真实的tcp连接对象，用于读写用户数据，用户关闭时，需要将此tcp对象关闭
	conn net.Conn
	//绑定server
	server *Server
}

func NewUser(conn net.Conn, server *Server) *User {
	userAddr := conn.RemoteAddr().String()

	user := &User{
		Name:   userAddr,
		Addr:   userAddr,
		C:      make(chan string),
		conn:   conn,
		server: server,
	}

	// 每次newUser的时候都为user启动一个监听user的goroutine
	go user.ListenUserMsg()

	return user
}

// 所以发给用户的消息，都推到用户的管道C
func (user *User) ListenUserMsg() {
	for {
		msg := <-user.C
		_, err := user.conn.Write([]byte(msg + "\r\n"))
		if err != nil {

		}
	}
}

// 上线
func (user *User) Online() {
	user.server.mapLock.Lock()
	user.server.OnlineMap[user.Name] = user
	user.server.mapLock.Unlock()
	user.server.BroadCast(user, "已上线")
}

// 下线
func (user *User) Offline() {
	user.server.mapLock.Lock()
	delete(user.server.OnlineMap, user.Name)
	user.server.mapLock.Unlock()
	user.server.BroadCast(user, "已下线")
}

// 消息处理
func (user *User) SendMsg(msg string) {
	user.conn.Write([]byte(msg + "\r\n"))
}

// 用户处理消息的业务
func (user *User) DoMessage(msg string) {
	if msg == "who" {
		user.server.mapLock.Lock()
		for _, u := range user.server.OnlineMap {
			onlineMsg := "[" + u.Addr + "]" + u.Name + ":" + "在线...\n"
			user.SendMsg(onlineMsg)
		}
		user.server.mapLock.Unlock()
	} else {
		user.server.BroadCast(user, msg)
	}
}
