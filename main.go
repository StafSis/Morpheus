package main

import "C"
import usercases "staf.com.br/morpheus/useCases"

//export GetToken
func GetToken(token string, url string) *C.char {
	newToken, _ := usercases.GetNewToken(token, url)
	return C.CString(newToken)
}

func main() {
}
