package server

import (
	"kill-pc/shared"
	"time"
)

func GetServerTimestamp() time.Time {
	return time.Now()
}

func HandleRequest(req shared.Request) shared.Response {
	now := time.Now()

	signatureToday := shared.GenerateSignature(now, req.TrackingNumber, req.ClientIP)
	signatureYesterday := shared.GenerateSignature(now.AddDate(0, 0, -1), req.TrackingNumber, req.ClientIP)

	if req.Signature == signatureToday || req.Signature == signatureYesterday {
		return shared.Response{
			Status: "Package status: In transit",
		}
	} else {
		return shared.Response{
			Status: "",
			Error:  "403 Forbidden",
		}
	}
}
