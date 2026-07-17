package shared

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

type Request struct {
	TrackingNumber string
	Signature      string
	ClientIP       string
}

type Response struct {
	Status string
	Error  string
}

const Salt = "some_secret_salt"

func GenerateSignature(timestamp time.Time, trackingNumber, clientIP string) string {
	date := timestamp.Format("2006-01-02")
	data := fmt.Sprintf("%s%s%s%s", date, Salt, trackingNumber, clientIP)
	h := hmac.New(sha256.New, []byte(Salt))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}
