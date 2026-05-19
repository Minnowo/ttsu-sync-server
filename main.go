package main

import (
	"context"
	"net/http"
	"os"

	"ttsu-server/src/cmd"

	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v3"
)

func main() {

	app := &cli.Command{
		Name:  "ttsu-server",
		Usage: "Ttsu Sync Server",
		Commands: []*cli.Command{
			{
				Name:   "run",
				Usage:  "start the HTTP server",
				Action: cmd.RunServer,
			},
			{
				Name:  "create-user",
				Usage: "create a new user account",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "username",
						Aliases:  []string{"u"},
						Usage:    "username for the new account",
						Required: true,
					},
					&cli.StringFlag{
						Name:     "password",
						Aliases:  []string{"p"},
						Usage:    "password for the new account",
						Required: true,
					},
				},
				Action: cmd.CreateUser,
			},
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		if err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("")
		}
	}
}
