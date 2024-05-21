package main

import (
	"fmt"

	usecases "staf.com.br/morpheus/useCases"
)

func main() {
	tokenReqUrl := usecases.BuildBearerRequestURL("https://relatorios.plataforma.betha.cloud/", "4c3f3e6a-c8e8-42c2-8554-705df9286cdd")
	fmt.Printf(usecases.GetTokenFromReqURL(tokenReqUrl))
}
