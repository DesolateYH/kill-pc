package client

import (
	"kill-pc/server"
	"kill-pc/shared"
	"time"
)

func GetPackageStatus(trackingNumber, clientIP string, serverTimestamp time.Time) shared.Response {
	signature := shared.GenerateSignature(serverTimestamp, trackingNumber, clientIP)

	request := shared.Request{
		TrackingNumber: trackingNumber,
		Signature:      signature,
		ClientIP:       clientIP,
	}

	// 模拟调用服务端
	return server.HandleRequest(request)
}
