package usecases

import (
	"fmt"
	"io"
	"log"
	"regexp"
	"strings"

	http "staf.com.br/morpheus/repositories/http"
)

func getAllScriptUrlsInPage(systemURL string, cloudHTML string) []string {
	var pattern string = `<script\s*src\s*="([^"]*)"`
	re := regexp.MustCompile(pattern)

	matches := re.FindAllStringSubmatch(cloudHTML, -1)
	if matches == nil {
		return nil
	}

	var scripts []string
	for _, match := range matches {
		scriptURL := match[1]
		if !strings.HasPrefix(scriptURL, "/") {
			scriptURL = "/" + scriptURL
		}
		scripts = append(scripts, systemURL+scriptURL)
	}
	return scripts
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

// Remove todos os espaços vazios em uma string
func removeWhiteSpaces(input string) string {
	return strings.ReplaceAll(input, " ", "")
}

// Recebe um objeto javascript como string e o transforma em um map[string]string
func turnObjectIntoMap(jsObject string) (map[string]string, error) {
	jsObject = removeWhiteSpaces(jsObject)

	re := regexp.MustCompile(`['"]{0,1}(\w+)['"]{0,1}:['"]{0,1}([^'"]*)['"]{0,1}`)
	matches := re.FindAllStringSubmatch(jsObject, -1)

	result := make(map[string]string, len(matches))
	for _, match := range matches {
		key, value := match[1], match[2]
		result[key] = value
	}
	return result, nil
}

// Procura, em uma string, o valor de um objeto javascript com o nome <varName>
func getObjectFromScript(script string, varName string) (string, error) {
	// regex below is supposed to match any "var <varName> = {}" and capture map content
	var pattern string = fmt.Sprintf(`(?:var\s+)?%s\s*[=:]\s*(\{[^}]*\})`, varName)
	re := regexp.MustCompile(pattern)

	matches := re.FindStringSubmatch(script)
	if matches == nil {
		return "", fmt.Errorf("no object found in script")
	}
	fmt.Println("Matches: ", matches)
	return matches[1], nil
}

func getObjectFromSecundaryScripts(scripts []string, varName string) (string, error) {
	for _, scriptURL := range scripts {
		script := reqSystemPage(scriptURL)
		if script == "" {
			continue
		}

		authenticationObject, err := getObjectFromScript(script, varName)
		if err == nil && authenticationObject != "" {
			return authenticationObject, nil
		}
	}
	return "", fmt.Errorf("no object found in scripts")
}

// Constrói a URL de requisição usada no get request para o novo Bearer Token
func BuildBearerRequestURL(systemURL string, previousToken string) string {
	const DEFAULT_URL_FORMAT = "https://plataforma-oauth.betha.cloud/auth/oauth2/authorize?response_type=token&client_id=%s&redirect_uri=%s&scope=%s&bth_ignore_origin=true&previous_access_token=%s"

	if previousToken == "" || systemURL == "" {
		return ""
	}

	cloudHTML := reqSystemPage(systemURL)
	if cloudHTML == "" {
		log.Println("Erro ao obter arquivo HTML da Betha Cloud")
		return ""
	}

	authenticationObject, err := getObjectFromScript(cloudHTML, "authentication")
	if err != nil || authenticationObject == "" {
		log.Printf("Objeto de autenticação não encontrado em HTML principal enviado pela Betha Cloud: %v\n", err)
		log.Println("Tentando obter objeto de autenticação de scripts secundários")

		authenticationObject, err = getObjectFromSecundaryScripts(getAllScriptUrlsInPage(systemURL, cloudHTML), "authentication")

		if err != nil || authenticationObject == "" {
			log.Printf("Objeto de autenticação não encontrado em scripts secundários: %v\n", err)
			return ""
		}
	}

	authenticationMap, err := turnObjectIntoMap(authenticationObject)
	if err != nil {
		log.Printf("Erro ao converter string de objeto JS em map: %v", err)
		return ""
	}
	fmt.Println("Authentication Map: ", authenticationMap)
	var (
		clientId    = authenticationMap["clientId"]
		scopes      = authenticationMap["scopes"]
		redirectURI = authenticationMap["redirectURI"]
	)

	if clientId == "" {
		return ""
	}

	if redirectURI == "" {
		redirectURI = fmt.Sprintf("https://%s/auth-callback.html", systemURL)
	}

	return fmt.Sprintf(DEFAULT_URL_FORMAT, clientId, redirectURI, scopes, previousToken)
}
