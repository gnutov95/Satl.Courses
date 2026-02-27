package handler

import (
	"crypto/rand"
)

const chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func IdGen(n int) string {
	b := make([]byte, n)
	r := make([]byte, n)
	rand.Read(r)
	for i := 0; i < n; i++ {
		b[i] = chars[int(r[i])%len(chars)]
	}
	return string(b)
}
