package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	clif "github.com/urfave/cli/v2"
	"staf.com.br/morpheus/cli"
	gettoken "staf.com.br/morpheus/cli/getToken"
	"staf.com.br/morpheus/controllers"
	usecases "staf.com.br/morpheus/useCases"
)

func handleCli() {
	token, url := gettoken.GetToken()
	newToken, timeToDie := usecases.GetNewToken(token, url)
	if newToken == "" || timeToDie == "" {
		fmt.Println("Erro ao buscar token")
	} else {
		fmt.Printf("\nToken: %s\nExpira em (segundos): %s\n", newToken, timeToDie)
	}
	fmt.Println("\n\nPressione qualquer tecla para continuar...")
	fmt.Scanln()
}

func handleApi(port string) {
	if port == "" {
		fmt.Print("Digite a porta para iniciar o servidor: (default = 9876)\n>")
		fmt.Scanln(&port)
	}
	controllers.StartWebAPI(port)
}

func handeAppArgs(args []string) {
	var mode string

	app := &clif.App{
		Flags: []clif.Flag{
			&clif.StringFlag{
				Name:        "mode",
				Value:       "",
				Usage:       "Modo de execução (api ou cli)",
				Destination: &mode,
			},
		},
		Action: func(cCtx *clif.Context) error {
			if mode == "cli" {
				handleCli()
			} else if mode == "api" {
				port := ""
				if cCtx.NArg() > 0 {
					portArg := cCtx.Args().Get(0)
					_, err := strconv.Atoi(portArg)
					if err == nil {
						port = portArg
					}
				}
				handleApi(port)
			} else {
				handleDefaultLoop()
			}
			return nil
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}

}

func handleDefaultLoop() {
	for {
		choice := cli.Home()
		switch choice {
		case "CLI":
			handleCli()
		case "API Web":
			handleApi("")
		default:
			os.Exit(0)
		}
	}
}

func main() {
	processArgs := os.Args
	if len(processArgs) > 1 {
		handeAppArgs(processArgs)
	} else {
		handleDefaultLoop()
	}

}
