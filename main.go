package main

import (
	"fmt"
	"os"

	"staf.com.br/morpheus/cli"
	gettoken "staf.com.br/morpheus/cli/getToken"
	"staf.com.br/morpheus/controllers"
	usecases "staf.com.br/morpheus/useCases"
)

func main() {
	for {
		choice := cli.Home()
		switch choice {
		case "CLI":
			token, url := gettoken.GetToken()
			newToken, timeToDie := usecases.GetNewToken(token, url)
			if newToken == "" || timeToDie == "" {
				fmt.Println("Erro ao buscar token")
			} else {
				fmt.Printf("\nToken: %s\nExpira em (segundos): %s\n", newToken, timeToDie)
			}
			fmt.Println("\n\nPressione qualquer tecla para continuar...")
			fmt.Scanln()

		case "API Web":
			var port string
			fmt.Print("Digite a porta para iniciar o servidor: (default = 9876)\n>")
			fmt.Scanln(&port)
			controllers.StartWebAPI(port)

		default:
			os.Exit(0)
		}

	}

}
