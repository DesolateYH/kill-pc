package main

import (
	"fmt"
	"kill-pc/client"
	"kill-pc/server"
)

func main() {
	// 模拟成功的调用
	serverTime := server.GetServerTimestamp()
	successResponse := client.GetPackageStatus("123456789", "192.168.1.1", serverTime)
	fmt.Println("Success case:")
	fmt.Printf("Status: %s, Error: %s\n", successResponse.Status, successResponse.Error)

	// 模拟失败的调用（使用错误的时间戳）
	wrongTime := serverTime.AddDate(0, 0, -2) // 使用两天前的时间戳
	failureResponse := client.GetPackageStatus("123456789", "192.168.1.1", wrongTime)
	fmt.Println("\nFailure case:")
	fmt.Printf("Status: %s, Error: %s\n", failureResponse.Status, failureResponse.Error)
}
