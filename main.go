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
				Name:  "run",
				Usage: "start the HTTP server",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "host",
						Sources: cli.EnvVars("TTSU_HOST"),
						Value:   "0.0.0.0",
						Usage:   "address to listen on",
					},
					&cli.IntFlag{
						Name:    "port",
						Sources: cli.EnvVars("TTSU_PORT"),
						Value:   8080,
						Usage:   "port to listen on",
					},
					&cli.StringFlag{
						Name:    "hmac-secret",
						Sources: cli.EnvVars("TTSU_HMAC_SECRET"),
						Value:   "change-me",
						Usage:   "secret used to sign auth tokens - must be changed before running anywhere other than localhost",
					},
					&cli.StringFlag{
						Name:    "storage-folder",
						Sources: cli.EnvVars("TTSU_STORAGE_FOLDER"),
						Value:   "./data",
						Usage:   "folder uploaded book data is written to",
					},
					&cli.StringFlag{
						Name:    "temp-folder",
						Sources: cli.EnvVars("TTSU_TEMP_FOLDER"),
						Value:   "./tmp",
						Usage:   "folder used for temporary files during upload",
					},
					&cli.Int64Flag{
						Name:    "max-upload-size",
						Sources: cli.EnvVars("TTSU_MAX_UPLOAD_SIZE"),
						Value:   1024 * 1024 * 50,
						Usage:   "maximum accepted upload size in bytes",
					},
					&cli.Int64Flag{
						Name:    "form-memory-size",
						Sources: cli.EnvVars("TTSU_FORM_MEMORY_SIZE"),
						Value:   1024 * 1024 * 50,
						Usage:   "maximum multipart form data kept in memory (in bytes) before spilling to temp-folder",
					},
					&cli.BoolFlag{
						Name:    "require-auth",
						Sources: cli.EnvVars("TTSU_REQUIRE_AUTH"),
						Value:   true,
						Usage:   "require authentication on protected routes - only meant to be disabled for local testing",
					},
				},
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
