package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
)

type Client struct {
	ServerIp   string
	ServerPort int
	Name       string
	conn       net.Conn
	flag       int // 当前client模式
}

func NewClient(serverIp string, serverPort int) *Client {
	// 链接server
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", serverIp, serverPort))
	if err != nil {
		fmt.Println(err)
		return nil
	}
	// 初始化
	client := &Client{
		ServerIp:   serverIp,
		ServerPort: serverPort,
		conn:       conn,
		flag:       999,
	}

	return client

}

func (client *Client) DealResponse() {
	// 一旦client.conn有数据，就直接拷到copy到stdout标准输出上，永久阻塞监听
	io.Copy(os.Stdout, client.conn)
}

func (client *Client) menu() bool {
	var flag int

	fmt.Println("1.公聊模式")
	fmt.Println("2.私聊模式")
	fmt.Println("3.更新用户名")
	fmt.Println("0.退出")

	_, err := fmt.Scanln(&flag)
	if err != nil {
		return false
	}

	// 不合法
	if flag < 0 || flag > 3 {
		fmt.Println("请输入合法的命令！")
		return false
	}

	client.flag = flag
	return true
}

func (client *Client) UpdateName() bool {
	fmt.Println(">>>>>请输入用户名")
	fmt.Scanln(&client.Name)

	sendMsg := "/rename " + client.Name + "\n"
	_, err := client.conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("conn.Write err: ", err)
		return false
	}
	return true
}

//func (client *Client) GlobalChat() bool {
//	var msg string
//	fmt.Print(">>>>>")
//	fmt.Scanln(&msg)
//
//	sendMsg := msg + "\n"
//	_, err := client.conn.Write([]byte(sendMsg))
//	if err != nil {
//		fmt.Println("conn.Write err: ", err)
//		return false
//	}
//	return true
//}

func (client *Client) PubChat() bool {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("请输入聊天内容，/exit退出")
		chatMsg, _ := reader.ReadString('\n')
		chatMsg = strings.TrimSpace(chatMsg)

		if chatMsg == "/exit" {
			break
		}

		if chatMsg == "" {
			continue
		}

		// 发给服务器
		sendMsg := chatMsg + "\n"
		_, err := client.conn.Write([]byte(sendMsg))
		if err != nil {
			fmt.Println("conn.Write err: ", err)
			break
		}
	}

	return true
}

//func (client *Client) PivChat() bool {
//	reader := bufio.NewReader(os.Stdin)
//
//	fmt.Println("<username> <message>")
//	fmt.Print(">>>>>")
//	msg, _ := reader.ReadString('\n')
//	msg = strings.TrimSpace(msg)
//
//	parts := strings.SplitN(msg, " ", 2)
//	if len(parts) != 2 {
//		fmt.Println("格式错误：请输入：<username> <message>")
//		return false
//	}
//
//	sendMsg := "/tell " + parts[0] + " " + parts[1] + "\n"
//	_, err := client.conn.Write([]byte(sendMsg))
//	if err != nil {
//		fmt.Println("conn.Write err: ", err)
//		return false
//	}
//	return true
//}

// 查询+私聊
func (client *Client) SelectUsers() {
	sendMsg := "/who\n"
	_, err := client.conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("conn.Write err: ", err)
		return
	}
}

func (client *Client) PivChat() bool {
	reader := bufio.NewReader(os.Stdin)

	client.SelectUsers()

	for {
		fmt.Println(">>>>>格式<username> <message>，输入/exit退出")
		msg, _ := reader.ReadString('\n')
		msg = strings.TrimSpace(msg)

		if msg == "/exit" {
			break
		}

		parts := strings.SplitN(msg, " ", 2)
		if len(parts) != 2 {
			fmt.Println("格式错误：请输入：<username> <message>")
			return false
		}
		sendMsg := "/tell " + parts[0] + " " + parts[1] + "\n"
		_, err := client.conn.Write([]byte(sendMsg))
		if err != nil {
			fmt.Println("conn.Write err: ", err)
			return false
		}
	}

	return true
}

func (client *Client) Run() {
	for client.flag != 0 {
		for !client.menu() {

		}
		// 不同模式处理不同的业务
		switch client.flag {
		case 1:
			fmt.Println("公聊模式选择...")
			client.PubChat()
			break
		case 2:
			fmt.Println("私聊模式选择...")
			client.PivChat()
			break
		case 3:
			fmt.Println("更新用户名模式选择...")
			client.UpdateName()
			break
		}
	}
}

var serverIp string
var serverPort int

// ./client -ip 127.0.0.1 -port 8888
func init() {
	flag.StringVar(&serverIp, "ip", "127.0.0.1", "设置服务器IP地址(默认是127.0.0.1）")
	flag.IntVar(&serverPort, "port", 8888, "设置服务器端口(默认是8888)")
}

func main() {
	// 命令行解析
	flag.Parse()

	client := NewClient(serverIp, serverPort)
	if client == nil {
		fmt.Println(">>>>>>>连接失败！")
		return
	}

	// 单独开启一个goroutine去处理server回执消息
	go client.DealResponse()

	fmt.Println(">>>>>>>>连接成功！")

	// 启动客户端业务
	client.Run()
}
