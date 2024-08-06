// #include <stdlib.h>
package main

import "C"

import (
	"log"

	usecases "staf.com.br/morpheus/useCases"
)

//export GetNewToken
func GetNewToken(token *C.char, url *C.char) *C.char {
	newToken, _ := usecases.GetNewToken(C.GoString(token), C.GoString(url))
	return C.CString(newToken)
}

func main() {
	token := GetNewToken(
		C.CString("1fa36655-d9bf-458a-a415-05fe48c47dda"),
		C.CString("scripts.plataforma.betha.cloud"),
	)
	log.Println(C.GoString(token))
}
