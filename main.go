package main

import (
	"fmt"

	repositories_http "staf.com.br/morpheus/repositories/http"
	usecases "staf.com.br/morpheus/useCases"
)

func main() {
	res := usecases.BuildBearerRequestURL("https://relatorios.plataforma.betha.cloud/", "4c3f3e6a-c8e8-42c2-8554-705df9286cdd")
	fmt.Printf("Result: %s\n", res)

	resGet, error := repositories_http.GetFromURL(res, nil)

	if error != nil {
		fmt.Printf("Error: %s\n", error)
		return
	}

	// make request to get 'resGet' url, but without following redirect
	resGet, error = repositories_http.GetFromURL(resGet.Request.URL.String(), nil)
	if error != nil {
		fmt.Printf("Error: %s\n", error)
		return
	}

	//Print the response body and response headers
	fmt.Printf("Response Body: %s\n", resGet.Body)
	fmt.Printf("Response Headers: %s\n", resGet.Header)
}
