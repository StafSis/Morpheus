package usecases

import (
	"fmt"
	"log"
	"strings"

	repositories_http "staf.com.br/morpheus/repositories/http"
)

func extractPropertieFromURL(url string, propertieKey string) string {
	propertieKey = propertieKey + "="
	start := strings.Index(url, propertieKey)
	if start == -1 {
		return ""
	}

	end := strings.Index(url[start:], "&")

	return url[start+len(propertieKey) : start+end]
}

/*
Recebe uma URL e retorna o token de acesso e o tempo de vida do token.
*/
func getTokenFromReqURL(url string) (string, string) {
	middleRequest, error := repositories_http.GetFromURL(url, nil)
	if error != nil || middleRequest == nil {
		if error == nil {
			log.Printf("Erro desconhecido em requisicao para URL: %s\n", url)
			return "", ""
		}
		log.Printf("Error: %s\n", error)
		return "", ""
	}

	getTokenURL := (middleRequest.Header["Location"][0])

	finalRequest, error := repositories_http.GetFromURL(getTokenURL, nil)
	if error != nil {
		fmt.Printf("Error: %s\n", error)
		return "", ""
	}
	finalUrl := (finalRequest.Header["Location"][0])

	accesToken := extractPropertieFromURL(finalUrl, "access_token")
	timeToDie := extractPropertieFromURL(finalUrl, "expires_in")
	return accesToken, timeToDie
}

func GetNewToken(token string, url string) (string, string) {
	tokenReqUrl := BuildBearerRequestURL(url, token)
	if tokenReqUrl == "" {
		return "", ""
	}
	access_token, timeToDie := getTokenFromReqURL(tokenReqUrl)
	return access_token, timeToDie
}
