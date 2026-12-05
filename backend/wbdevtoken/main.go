package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func main() {
	now := time.Now()
	claims := map[string]interface{}{"identity": 1, "roleid": 1, "rolekey": "admin", "nice": "admin", "datascope": "1", "rolename": "系统管理员", "deptid": 1, "exp": now.Add(2 * time.Hour).Unix(), "orig_iat": now.Unix()}
	payload, _ := json.Marshal(claims)
	signing := b64([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + b64(payload)
	mac := hmac.New(sha256.New, []byte(os.Getenv("ADMIN_SECRET")))
	mac.Write([]byte(signing))
	fmt.Println(signing + "." + b64(mac.Sum(nil)))
}
