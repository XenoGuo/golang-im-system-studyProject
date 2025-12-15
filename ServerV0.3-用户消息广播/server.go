package main

import (
	"fmt"
	"io"
	"net"
	"sync"
)

type Server struct {
	Ip   string
	Port int
	// 在线用户列表
	OnlineMap map[string]*User
	// 读写锁，读写OnlineMap时
	mapLock sync.RWMutex
	// 消息广播，用于全局广播的管道
	GlobalMessage chan string
}

// 广播消息的方法
func (this *Server) BroadCast(user *User, msg string) {
	sendMsg := "[" + user.Addr + "]" + user.Name + ":" + msg
	this.GlobalMessage <- sendMsg
}

// 监听Message广播消息channel的goroutine，一旦有消息就发送给全部的在线用户
func (this *Server) ListenGlobalMessage() {
	for {
		msg := <-this.GlobalMessage
		this.mapLock.Lock()
		for _, user := range this.OnlineMap {
			user.C <- msg
		}
		this.mapLock.Unlock()
	}
}

// 处理每一个连接
func (this *Server) Handler(conn net.Conn) {
	//...当前链接的业务
	//fmt.Println("链接建立成功")

	// 用户上线提醒 + 加入在线用户列表
	user := NewUser(conn)

	this.mapLock.Lock()
	this.OnlineMap[user.Name] = user
	this.mapLock.Unlock()

	this.BroadCast(user, "已上线")

	// 扩展：监听用户发消息 ｜ 监听用户下线
	// 接收客户端发送的信息
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := conn.Read(buf)
			if n == 0 {
				this.BroadCast(user, "下线")
				return
			}

			if err != nil && err == io.EOF {
				fmt.Println("Conn Read err:", err)
				return
			}

			// 提取用户信息
			msg := string(buf[:n-1])

			// 广播
			this.BroadCast(user, msg)
		}
	}()

}

// 创建一个server的接口
func NewServer(ip string, port int) *Server {
	server := Server{
		Ip:   ip,
		Port: port,
		// 初始化在线用户列表
		OnlineMap: make(map[string]*User),
		// 初始化全局消息管道
		GlobalMessage: make(chan string),
	}
	return &server
}

// 启动服务器的接口
func (this *Server) Start() {
	//socket listener
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", this.Ip, this.Port))
	if err != nil {
		fmt.Println("net.Listen err", err)
		return
	}
	//close listen socket
	defer listener.Close()

	// 启动监听go程
	go this.ListenGlobalMessage()

	for {
		//accept
		accept, err := listener.Accept()
		if err != nil {
			fmt.Println("listener.Accept err", err)
			continue
		}
		//do handler 每有一个连接进来的时候，去Handler处理连接
		go this.Handler(accept)
	}

}
