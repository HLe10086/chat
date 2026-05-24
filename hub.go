package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

// 这里是总台小黑屋里的所有东西
// 虽然写在 hub.go 里，但因为包名还是 package main，所以 main.go 和 handler.go 都能直接用

var (
	// clients 是所有在线客人的花名册
	// key 是客人的身份证（conn 或 wsConn），value 是客人档案卡
	clients = make(map[interface{}]*Client)

	// rooms 是所有房间的入住登记表
	// 比如 rooms["大厅"] = {conn1: true, conn2: true}
	// 表示大厅里目前有 conn1 和 conn2 两位客人
	rooms = make(map[string]map[interface{}]bool)

	// 三个对讲机频道，服务员通过它们向总台汇报
	joins  = make(chan *Client)                        // 有客人来或换房间
	leaves = make(chan interface{})                    // 有客人走了
	texts  = make(chan struct{ key interface{}; msg string }) // 有客人发消息

	// upgrader 是把普通 HTTP 连接升级成 WebSocket 连接的工具
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
)

// manager 是总台调度员，只有他一个人，永远在这个循环里等着
// 他通过 select 同时监听三个频道，哪个频道有消息就处理哪个
func manager() {
	for {
		select {
		case c := <-joins: // 有客人来或换房间
			// 如果这个人已经在其他房间，先把他从旧房间踢掉
			if old, ok := clients[c.key()]; ok {
				delete(rooms[old.room], old.key())
				if(len(rooms[old.room]) == 0) {
					delete(rooms, old.room)
				}
				broadcast(old.room, old.name+" 离开了"+old.room)
			} else if !ok{
				c.send("你在: " + c.room)
			}

			// 登记入住
			clients[c.key()] = c
			if rooms[c.room] == nil {
				rooms[c.room] = make(map[interface{}]bool)
			}
			rooms[c.room][c.key()] = true
			broadcast(c.room, c.name+" 进入 "+c.room)

		case key := <-leaves: // 有客人断开连接
			if c, ok := clients[key]; ok {
				delete(rooms[c.room], key)
				broadcast(c.room, c.name+" 走了")
				delete(clients, key)
			}

		case t := <-texts: // 有客人发消息
			if c, ok := clients[t.key]; ok {
				broadcast(c.room, c.name+": "+t.msg)
			}
		}
	}
}

// broadcast 向某个房间的所有客人广播一条消息
// 同时也打印在服务器控制台，方便调试
func broadcast(room, msg string) {
	fmt.Printf("[%s] %s\n", room, msg)
	for key := range rooms[room] {
		if c, ok := clients[key]; ok {
			c.send(msg)
		}
	}
}
