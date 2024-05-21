package usecases

import (
	"fmt"
	"io"
	"strings"

	http "staf.com.br/morpheus/repositories/http"
)

func reqSystemPage(systemUrl string) string {
	if systemUrl == "" {
		return ""
	}
	if !strings.HasPrefix(systemUrl, "http://") && !strings.HasPrefix(systemUrl, "https://") {
		systemUrl = "https://" + systemUrl
	}

	res, err := http.GetFromUrlWithRetry(systemUrl, nil, 3)
	if err != nil || res == nil {
		return ""
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return ""
	}
	return string(body)
}

func getJSfromHTML(content string) string {
	start, end := strings.Index(content, "{"), strings.Index(content, "}")
	if start == -1 || end == -1 {
		return ""
	}
	return content[start : end+1]
}

func getPropertiesFromObject(content string, properties []string) map[string]string {
	res := make(map[string]string)
	for _, propKey := range properties {
		start := strings.Index(content, propKey)
		if start == -1 {
			continue
		}

		end := start + len(propKey) + 1
		if string(content[end]) == "'" || string(content[end]) == "\"" {
			end += 1
		}
		valStart := strings.Index(content[end:], "'")
		valEnd := strings.Index(content[end+valStart+1:], "'")

		if valStart == -1 && valEnd == -1 {
			valStart = strings.Index(content[end:], "\"")
			valEnd = strings.Index(content[end+valStart+1:], "\"")
		}

		if valStart != -1 && valEnd != -1 {
			res[propKey] = content[end+valStart+1 : end+valStart+valEnd+1]
		}
	}
	return res
}

func BuildBearerRequestURL(systemUrl string, previousToken string) string {
	const DEFAULT_URL_FORMAT = "https://plataforma-oauth.betha.cloud/auth/oauth2/authorize?response_type=token&client_id=%s&redirect_uri=%s&scope=%s&bth_ignore_origin=true&previous_access_token=%s"

	if previousToken == "" || systemUrl == "" {
		return ""
	}

	jsContent := getJSfromHTML(reqSystemPage(systemUrl))

	properties := []string{"clientId", "scopes"}
	props := getPropertiesFromObject(jsContent, properties)

	var (
		client_id    = props["clientId"]
		scopes       = props["scopes"]
		redirect_uri = fmt.Sprintf("https://%s/auth/callback.html", TreatUrl(systemUrl))
	)

	if client_id == "" || scopes == "" {
		return ""
	}

	return fmt.Sprintf(DEFAULT_URL_FORMAT, client_id, redirect_uri, scopes, previousToken)
}
