
package conversion

import (
	"strings"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func EncodeBase62(id int64) string {
	if id == 0 {
		return "0"
	}

	if id < 0 {
		return ""
	}

	var encoded strings.Builder

	for id > 0 {
		remainder := id % 62
		encoded.WriteByte(alphabet[remainder])
		id /= 62
	}

	result := []byte(encoded.String())

	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return string(result)
}
