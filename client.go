package main

import (
	"fmt"
	"net"

	"github.com/gorilla/websocket"
)

// Client 是客人的档案卡
// 不管是从 TCP 小门进来的，还是从 WebSocket 大门进来的，都统一用这个结构体记录
type Client struct {
	conn   net.Conn          // TCP 客人的连接
	wsConn *websocket.Conn   // WebSocket 客人的连接
	name   string            // 客人的名字
	room   string            // 当前所在的房间
	isWeb  bool              // true 表示是 WebSocket 客人，false 表示是 TCP 客人
}

// key 返回这个客人的唯一标识
// 同一个客人不能同时占两个座位，所以用连接本身当身份证
func (c *Client) key() interface{} {
	if c.isWeb {
		return c.wsConn
	}
	return c.conn
}

// send 给这个客人发一条消息
// 如果客人走的大门，用 WebSocket 发；如果走的小门，用 TCP 发
func (c *Client) send(msg string) {
	if c.isWeb {
		c.wsConn.WriteMessage(websocket.TextMessage, []byte(msg))
	} else {
		fmt.Fprintln(c.conn, msg)
	}
}
