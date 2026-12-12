package middleware

import (
	"encoding/json"
	"strconv"
)

func fmtInt(n int64) string { return strconv.FormatInt(n, 10) }

func jsonMarshal(v interface{}) ([]byte, error) { return json.Marshal(v) }

// jsonRaw 把缓存的 JSON 字符串包装成 RawMessage，写回时保持对象结构而非转义字符串
func jsonRaw(s string) json.RawMessage { return json.RawMessage(s) }
