package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Response 响应数据结构
type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data"`
	Timestamp int64       `json:"timestamp"`
}

// healthCheck 健康检查接口
func healthCheck(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Code:      200,
		Message:   "Order 服务运行正常",
		Data:      map[string]string{"status": "healthy", "service": "order"},
		Timestamp: time.Now().Unix(),
	}
	sendJSON(w, response)
}

// getData 测试数据接口
func getData(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Code:    200,
		Message: "成功",
		Data: map[string]interface{}{
			"service": "order",
			"name":    "订单服务",
			"version": "1.0.0",
			"orders": []string{
				"订单 001",
				"订单 002",
				"订单 003",
			},
		},
		Timestamp: time.Now().Unix(),
	}
	sendJSON(w, response)
}

// sendJSON 发送 JSON 响应
func sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func main() {
	// 注册路由
	http.HandleFunc("/health", healthCheck)
	http.HandleFunc("/api/data", getData)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "欢迎使用测试服务！可用接口：/health, /api/data")
	})

	// 启动服务
	port := ":8080"
	fmt.Printf("服务启动在端口 %s\n", port)
	fmt.Println("可用接口:")
	fmt.Println("  - GET /health  健康检查")
	fmt.Println("  - GET /api/data  获取测试数据")

	log.Fatal(http.ListenAndServe(port, nil))
}
