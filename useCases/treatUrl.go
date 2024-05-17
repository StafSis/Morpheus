package usecases

import "strings"

func TreatUrl(url string) string {
	url = strings.Replace(url, "http://", "", 1)
	url = strings.Replace(url, "https://", "", 1)
	url = strings.Replace(url, "www.", "", 1)
	url = strings.ReplaceAll(url, "/", "")
	return url
}
