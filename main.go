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

func runCliOption() {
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

func runApiOption(port string) {
	if port == "" {
		fmt.Print("Digite a porta para iniciar o servidor: (default = 9876)\n>")
		fmt.Scanln(&port)
	}
	controllers.StartWebAPI(port)
}

func handleAppArgs() {
	var mode string
	var token string
	var url string

	app := &clif.App{
		Name:      "Morpheus",
		Copyright: "Staf Sistemas ©2024",
		HelpName:  "morpheus",
		Usage:     "Ferramenta de auto-renovacao de tokens",
		UsageText: "morpheus [global options - modo de execucao]",
		Flags: []clif.Flag{
			&clif.StringFlag{
				Name:        "mode",
				Value:       "",
				Usage:       "modo de execução [api | cli]",
				Aliases:     []string{"m"},
				Destination: &mode,
			},
			&clif.StringFlag{
				Name:        "token",
				Value:       "",
				Usage:       "",
				Aliases:     []string{"t"},
				Destination: &token,
			},
			&clif.StringFlag{
				Name:        "url",
				Value:       "",
				Usage:       "",
				Aliases:     []string{"u"},
				Destination: &url,
			},
		},
		Action: func(cCtx *clif.Context) error {
			if mode == "cli" {
				runCliOption()
			} else if mode == "api" {
				port := ""
				if cCtx.NArg() > 0 {
					portArg := cCtx.Args().Get(0)
					_, err := strconv.Atoi(portArg)
					if err == nil {
						port = portArg
					}
				}
				runApiOption(port)
			} else if token != "" && url != "" {
				newToken, timeToDie := usecases.GetNewToken(token, url)
				fmt.Println(newToken, ":", timeToDie)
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
			runCliOption()
		case "API Web":
			runApiOption("")
		default:
			os.Exit(0)
		}
	}
}

func main() {
	processArgs := os.Args
	if len(processArgs) > 1 {
		handleAppArgs()
	} else {
		handleDefaultLoop()
	}
}
