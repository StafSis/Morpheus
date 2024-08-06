package usecases

import "strings"

func TreatUrl(url string) string {
	url = strings.TrimSpace(url)
	url = strings.TrimPrefix(url, "\"")
	url = strings.TrimSuffix(url, "\"")
	url = strings.TrimSpace(url)
	url = strings.Replace(url, "http://", "", 1)
	url = strings.Replace(url, "https://", "", 1)
	url = strings.Replace(url, "www.", "", 1)
	url = strings.ReplaceAll(url, "/", "")
	return url
}

func TreatToken(token string) string {
	token = strings.TrimSpace(token)
	token = strings.TrimPrefix(token, "\"")
	token = strings.TrimSuffix(token, "\"")
	token = strings.TrimSpace(token)
	token = strings.TrimPrefix(token, "Bearer ")
	return token
}
