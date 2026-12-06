package utils

import "encoding/base64"

func Base64(value string) string {
	return base64.StdEncoding.EncodeToString([]byte(value))
}
