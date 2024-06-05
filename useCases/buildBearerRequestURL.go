package usecases

import (
	"fmt"
	"io"
	"strings"
	"regexp"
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

func reqSystemPage(systemURL string) string {
	if systemURL == "" {
		return ""
	}

	if !strings.HasPrefix(systemURL, "http://") && !strings.HasPrefix(systemURL, "https://") {
		systemURL = "https://" + systemURL
	}

	res, err := http.GetFromUrlWithRetry(systemURL, nil, 3)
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

// * Removes all empty space, used for easier parsing of strings
func removeWhiteSpaces(input string) string {
	re := regexp.MustCompile(`\s`)
	return re.ReplaceAllString(input, "")
}

// * Receives a javascript object as string an turns it into a map
func turnObjectIntoMap(jsObject string) (map[string]string, error) {
	jsObject = removeWhiteSpaces(jsObject)

	re := regexp.MustCompile(`(\w+):'([^']*)'`) // matches key value pairs
	matches := re.FindAllStringSubmatch(jsObject, -1)

	result := make(map[string]string, len(matches))
	for _, match := range matches {
		key, value := match[1], match[2]
		result[key] = value
	}
	return result, nil
}

// * Creates a regex that searches for a specific var name.
// Should fix issue where first instance of {} in HTML is not the js map containing authentication data
func getObjectFromScript(script string, varName string) (string, error) {
	// regex below is supposed to match any "var <varName> = {}" and capture map content
	var pattern string = fmt.Sprintf(`var %s\s*=\s*(\{[^}]*\});`, varName)
	re := regexp.MustCompile(pattern)

	matches := re.FindStringSubmatch(script)
	if matches == nil {
		return "", fmt.Errorf("no object found in script")
	}
	return matches[1], nil
}

// * BuildBearerRequestURL Builds request URL used in get request for new Bearer Token
func BuildBearerRequestURL(systemURL string, previousToken string) string {
	const DEFAULT_URL_FORMAT = "https://plataforma-oauth.betha.cloud/auth/oauth2/authorize?response_type=token&client_id=%s&redirect_uri=%s&scope=%s&bth_ignore_origin=true&previous_access_token=%s"

	if previousToken == "" || systemURL == "" {
		return ""
	}

	cloudHTML := reqSystemPage(systemURL)
	if cloudHTML == "" {
		log.Println("Error getting HTML file from Betha Cloud")
		return ""
	}

	authenticationObject, err := getObjectFromScript(cloudHTML, "authentication")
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
		redirectURI = safeGet(authenticationMap, "redirectURI", fmt.Sprintf("https://%s/auth-callback.html", systemURL))
	)

	if clientId == "" || scopes == "" {
		return ""
	}

	return fmt.Sprintf(DEFAULT_URL_FORMAT, clientId, redirectURI, scopes, previousToken)
}
