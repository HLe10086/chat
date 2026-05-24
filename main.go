package main

import (
	"fmt"
	"net"
	"net/http"
)

// main 是老板，只负责做三件事：
// 1. 雇一个总台调度员（go manager）
// 2. 开 TCP 小门（供 Telnet/nc 用户连接）
// 3. 开 HTTP 大门（供浏览器访问网页和 WebSocket）
func main() {
	// 启动总台，让他先在后台守着对讲机
	go manager()

	// ========== 小门：TCP 聊天 ==========
	tcpListener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("TCP 启动失败:", err)
		return
	}
	defer tcpListener.Close()

	// 用一个单独的 goroutine 去不停地接受新连接
	// 这样 main 才能继续往下走，去开 HTTP 大门
	go func() {
		for {
			conn, err := tcpListener.Accept()
			if err != nil {
				continue // 如果某次接受出错，跳过这次，继续等下一个
			}
			// 每来一个客人，就雇一个专属服务员（goroutine）
			go handleTCP(conn)
		}
	}()

	// ========== 大门：HTTP + WebSocket ==========
	http.HandleFunc("/", serveHTML)   // 访问首页，看聊天网页
	http.HandleFunc("/ws", handleWS)  // 网页里的 WebSocket 连到这里

	fmt.Println("HTTP 跑在 :8081, TCP 跑在 :8080")
	fmt.Println("浏览器打开 http://localhost:8081")
	fmt.Println("命令行用: nc localhost 8080 或 telnet localhost 8080")

	// ListenAndServe 会阻塞在这里，永远运行
	http.ListenAndServe(":8081", nil)
}
