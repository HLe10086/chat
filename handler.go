package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
)

// handleTCP 专门服务从 Telnet/nc 等小工具进来的客人（小门）
// 每个客人会有一个独立的 goroutine 跑这个函数
func handleTCP(conn net.Conn) {
	defer conn.Close() // 函数结束时把连接关掉，避免资源泄漏

	// 第一步：问名字
	fmt.Fprintf(conn, "你叫啥: ")
	name, _ := bufio.NewReader(conn).ReadString('\n')
	name = strings.TrimSpace(name)

	// 创建档案卡，默认进大厅
	client := &Client{conn: conn, name: name, room: "大厅", isWeb: false}
	joins <- client // 向总台报告：来客人了

	// 第二步：循环读取客人说的每一句话
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := strings.TrimSpace(scanner.Text())

		// 特殊命令：/join 房间名，表示换房间
		if strings.HasPrefix(msg, "/join ") {
			newRoom := strings.TrimSpace(msg[6:])
			// 不要改旧档案卡，创建一张新卡，只换房间名
			newClient := &Client{
				conn:   client.conn,
				name:   client.name,
				room:   newRoom,
				isWeb:  client.isWeb,
			}
			joins <- newClient // 向总台报告：换房间了
			continue
		}

		// 普通消息，交给总台广播
		texts <- struct{ key interface{}; msg string }{conn, msg}
	}

	// 第三步：如果循环结束（客人断开或按了 Ctrl+C），向总台报告人走了
	leaves <- conn
}

// handleWS 专门服务从浏览器进来的客人（大门）
// 浏览器的 WebSocket 连接也是每个客人一个独立的 goroutine
func handleWS(w http.ResponseWriter, r *http.Request) {
	// 把普通 HTTP 升级为 WebSocket 连接
	ws, _ := upgrader.Upgrade(w, r, nil)
	defer ws.Close()

	// 第一步：问名字
	ws.WriteMessage(websocket.TextMessage, []byte("你叫啥: "))
	_, nameBytes, _ := ws.ReadMessage()
	name := strings.TrimSpace(string(nameBytes))

	// 创建档案卡
	client := &Client{wsConn: ws, name: name, room: "大厅", isWeb: true}
	joins <- client

	// 第二步：循环读取消息
	for {
		_, msgBytes, err := ws.ReadMessage()
		if err != nil {
			// 如果读取出错（比如浏览器关掉了），报告人走了
			leaves <- ws
			return
		}

		msg := strings.TrimSpace(string(msgBytes))
		if strings.HasPrefix(msg, "/join ") {
			newRoom := strings.TrimSpace(msg[6:])
			// 不要改旧档案卡，创建一张新卡，只换房间名
			newClient := &Client{
				wsConn: client.wsConn,
				name:   client.name,
				room:   newRoom,
				isWeb:  client.isWeb,
			}
			joins <- newClient
			continue
		}

		texts <- struct{ key interface{}; msg string }{ws, msg}
	}
}

// serveHTML 给浏览器客人看的前端页面
// 当浏览器访问 http://localhost:8081/ 时，返回这个网页
func serveHTML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

// html 是内嵌的网页代码
// 对于初学者项目，把 HTML 直接写在 Go 代码里最简单，不用额外带静态文件
const html = `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>聊天室</title>
<style>
body { font-family: sans-serif; max-width: 600px; margin: 0 auto; padding: 20px; }
#log { border: 1px solid #ccc; height: 400px; overflow-y: scroll; padding: 10px; margin-bottom: 10px; }
input { width: 70%; padding: 8px; }
button { width: 25%; padding: 8px; }
</style>
</head>
<body>
<h2>聊天室</h2>
<div id="log"></div>
<input id="msg" placeholder="打字回车发送，/join 房间名 切换">
<button onclick="send()">发送</button>
<script>
var ws = new WebSocket("ws://" + location.host + "/ws");
var log = document.getElementById("log");

ws.onmessage = function(e) {
    log.innerHTML += e.data + "<br>";
    log.scrollTop = log.scrollHeight;
};

function send() {
    var input = document.getElementById("msg");
    ws.send(input.value);
    input.value = "";
}
document.getElementById("msg").addEventListener("keypress", function(e) {
    if (e.key === "Enter") send();
});
</script>
</body>
</html>`
