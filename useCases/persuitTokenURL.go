package usecases

import (
	"fmt"
	"strings"

	repositories_http "staf.com.br/morpheus/repositories/http"
)

const TOKEN_KEYWORLD string = "access_token="

func extractTokenFromURL(url string) string {
	start := strings.Index(url, TOKEN_KEYWORLD)
	if start == -1 {
		return ""
	}

	end := strings.Index(url[start:], "&")

	return url[start+len(TOKEN_KEYWORLD) : start+end]
}

func GetTokenFromReqURL(url string) string {
	middleRequest, error := repositories_http.GetFromURL(url, nil)
	if error != nil {
		fmt.Printf("Error: %s\n", error)
		return ""
	}
	getTokenURL := (middleRequest.Header["Location"][0])

	finalRequest, error := repositories_http.GetFromURL(getTokenURL, nil)
	if error != nil {
		fmt.Printf("Error: %s\n", error)
		return ""
	}
	finalUrl := (finalRequest.Header["Location"][0])

	return extractTokenFromURL(finalUrl)
}
