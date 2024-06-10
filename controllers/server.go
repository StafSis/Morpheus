package controllers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	usecases "staf.com.br/morpheus/useCases"
)

func shutdown() {
	os.Exit(0)
}

func Default(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := r.URL.Query()
	errosParams := []string{}

	token := params.Get("token")
	if token == "" {
		errosParams = append(errosParams, "Token não informado (informar a partir de queryParam 'token')")
	}

	url := params.Get("url")
	if url == "" {
		errosParams = append(errosParams, "URL de sistema não informada (informar a partir de queryParam 'url')")
	}

	if len(errosParams) > 0 {
		errosContent := strings.Join(errosParams, "\",\"")
		fmt.Fprintf(w, "{\"erros\":[\"%s\"]}", errosContent)
		return
	}

	token = usecases.TreatToken(token)
	url = usecases.TreatUrl(url)
	newToken, timeToDie := usecases.GetNewToken(token, url)

	if newToken == "" || timeToDie == "" {
		fmt.Fprintf(w, "{\"erros\":[\"Erro ao obter novo token\"]}")
		return
	}

	fmt.Fprintf(w, "{")
	fmt.Fprintf(w, "  \"access_token\": \"%s\",", newToken)
	fmt.Fprintf(w, "  \"expires_in\": \"%s\"", timeToDie)
	fmt.Fprintf(w, "}")
}

func TurnOffServer(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "{\"message\": \"Servidor desligado\"}")
	log.Println("Desligando servidor")
	shutdown()
}

func StartWebAPI(portNumber string) {
	if portNumber == "" {
		portNumber = ":9876"
	} else {
		if !strings.HasPrefix(portNumber, ":") {
			portNumber = ":" + portNumber
		}
	}

	log.Println("Iniciando web API na porta", portNumber[1:])

	http.HandleFunc("/", Default)
	http.HandleFunc("/shutdown", TurnOffServer)

	err := http.ListenAndServe(portNumber, nil)
	if err != nil {
		log.Fatal("Erro ao iniciar web API: ", err)
	}
	log.Println("Web API iniciada na porta", portNumber)

}
