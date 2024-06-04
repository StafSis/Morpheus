package usecases

import (
	"fmt"
	"io"
	"strings"
	"regexp"
	"encoding/json"
	"log"

	http "staf.com.br/morpheus/repositories/http"
)

// * Get a value from a map using a key, if value doesn't exist returns the inputted default value
func safeGet[K comparable, V any](anyMap map[K]V, key K, defaultValue V) V {
	if value, exists := anyMap[key]; exists {
		return value
	}
	return defaultValue
}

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

// func getJSfromHTML(content string) string {
// 	start, end := strings.Index(content, "{"), strings.Index(content, "}")
// 	if start == -1 || end == -1 {
// 		return ""
// 	}
// 	return content[start : end+1]
// }

// func getPropertiesFromObject(content string, properties []string) map[string]string {
// 	res := make(map[string]string)
// 	for _, propKey := range properties {
// 		start := strings.Index(content, propKey)
// 		if start == -1 {
// 			continue
// 		}

// 		end := start + len(propKey) + 1
// 		if string(content[end]) == "'" || string(content[end]) == "\"" {
// 			end += 1
// 		}
// 		valStart := strings.Index(content[end:], "'")
// 		valEnd := strings.Index(content[end+valStart+1:], "'")

// 		if valStart == -1 && valEnd == -1 {
// 			valStart = strings.Index(content[end:], "\"")
// 			valEnd = strings.Index(content[end+valStart+1:], "\"")
// 		}

// 		if valStart != -1 && valEnd != -1 {
// 			res[propKey] = content[end+valStart+1 : end+valStart+valEnd+1]
// 		}
// 	}
// 	return res
// }

// * Receives a javascript object as string an turns it into a map
func turnObjectIntoMap(jsObject string) (map[string]string, error) {
	objectAsJson := strings.ReplaceAll(jsObject, `'`, `"`)
	
	re := regexp.MustCompile(`(?m)^\s*(\w+)\s*:`)
	objectAsJson = re.ReplaceAllString(objectAsJson, `"$1":`)

	var result map[string]string
	err := json.Unmarshal([]byte(objectAsJson), &result)
	if err != nil {
		return make(map[string]string), err
	}
	return result, nil
}

// * Creates a regex that searches for a specific var name.
// Should fix issue where first instance of {} in HTML is not the js map containing authentication data
func getObjectFromScript(script string, varName string) (string, error) {
	// regex below is supposed to math any "var varName = {}" and capture map content
	var pattern string = fmt.Sprintf(`var %s\s*=\s*(\{[^}]*\})`, varName)
	re := regexp.MustCompile(pattern)

	matches := re.FindStringSubmatch(script)
	if len(matches) < 1 {
		return "", fmt.Errorf("no object found in script")
	}
	return matches[1], nil
}

func BuildBearerRequestURL(systemUrl string, previousToken string) string {
	const DEFAULT_URL_FORMAT = "https://plataforma-oauth.betha.cloud/auth/oauth2/authorize?response_type=token&client_id=%s&redirect_uri=%s&scope=%s&bth_ignore_origin=true&previous_access_token=%s"

	if previousToken == "" || systemUrl == "" {
		return ""
	}

	cloudHtml := reqSystemPage(systemUrl)
	if cloudHtml == "" {
		log.Println("Error getting HTML file from Betha Cloud")
		return ""
	}

	authenticationObject, err := getObjectFromScript(cloudHtml, "authentication")
	if err != nil {
		log.Printf("Authentication object not found: %v", err)
		return ""
	}

	authenticationMap, err := turnObjectIntoMap(authenticationObject)
	if err != nil {
		log.Printf("Error when coverting to map: %v", err)
		return ""
	}

	var (
		clientId    = safeGet(authenticationMap, "clientId", "")
		scopes      = safeGet(authenticationMap, "scopes", "")
		redirectURI = safeGet(authenticationMap, "redirectURI", fmt.Sprintf("https://%s/auth-callback.html", systemUrl))
	)

	if clientId == "" || scopes == "" {
		return ""
	}

	return fmt.Sprintf(DEFAULT_URL_FORMAT, clientId, redirectURI, scopes, previousToken)
}
