// #include <stdlib.h>
package morpheus

import "C"

import (
	usecases "staf.com.br/morpheus/useCases"
)

//export GetNewToken
func GetNewToken(token string, url string) string {
	newToken, _ := usecases.GetNewToken((token), (url))
	return (newToken)
}
