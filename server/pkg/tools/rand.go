package tools

import "math/rand"

const strPool = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func RandStr(l int) (ans string) {
	for i := 0; i < l; i++ {
		ans += string(strPool[rand.Intn(len(strPool))])
	}
	return
}
