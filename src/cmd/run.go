package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"ttsu-server/src/api"
	"ttsu-server/src/config"
	"ttsu-server/src/ui"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v3"
	bolt "go.etcd.io/bbolt"
)

const defaultHMACSecret = "change-me"

func RunServer(ctx context.Context, cmd *cli.Command) error {

	config.HMACSecret = []byte(cmd.String("hmac-secret"))
	config.StorageFolder = cmd.String("storage-folder")
	config.TempFolder = cmd.String("temp-folder")
	config.MaxUploadSize = cmd.Int64("max-upload-size")
	config.FormMemorySize = cmd.Int64("form-memory-size")
	config.RequireAuth = cmd.Bool("require-auth")

	if string(config.HMACSecret) == defaultHMACSecret {
		log.Warn().Msg("hmac-secret is set to the default value - set --hmac-secret or TTSU_HMAC_SECRET before exposing this server beyond localhost")
	}

	os.MkdirAll(config.StorageFolder, 0755)
	os.MkdirAll(config.TempFolder, 0755)

	addr := fmt.Sprintf("%s:%d", cmd.String("host"), cmd.Int("port"))

	r := mux.NewRouter()
	r.Use(api.LoggingMiddleware(log.Logger))
	r.Use(api.Cors)

	srv := &http.Server{
		Handler:        r,
		Addr:           addr,
		WriteTimeout:   15 * time.Second,
		ReadTimeout:    15 * time.Second,
		MaxHeaderBytes: 2 * 1024,
	}

	db, err := openDB(ctx)
	if err != nil {
		return fmt.Errorf("could not open database: %w", err)
	}
	defer db.Close()

	boltDb, err := bolt.Open("metadata.db", 0600, nil)
	if err != nil {
		return fmt.Errorf("could not open bolt database: %w", err)
	}
	defer boltDb.Close()

	tsu := &api.TsuApi{SqliteDb: db}

	r.HandleFunc("/login", tsu.Login).Methods(http.MethodPost)
	r.Handle("/user/key", tsu.AuthMiddleware(http.HandlerFunc(tsu.CreateAPIKey))).Methods(http.MethodPost)
	r.Handle("/user/key/revoke", tsu.AuthMiddleware(http.HandlerFunc(tsu.RevokeAPIKey))).Methods(http.MethodPost)
	r.Handle("/user/keys", tsu.AuthMiddleware(http.HandlerFunc(tsu.ListAPIKeys))).Methods(http.MethodGet)

	r.HandleFunc("/debug", tsu.Debug)

	apiRoutes := r.NewRoute().Subrouter()
	apiRoutes.Use(tsu.APIKeyMiddleware)
	apiRoutes.HandleFunc("/debug", tsu.Debug)
	apiRoutes.HandleFunc("/file", tsu.UploadFile)
	apiRoutes.HandleFunc("/file/{fileId}", tsu.ReadFileData)
	apiRoutes.HandleFunc("/folder", tsu.CreateFolder)
	apiRoutes.HandleFunc("/delete/{id}", tsu.DeletePath)
	apiRoutes.HandleFunc("/list/{folderId}", tsu.ListDirectoryFiles)

	r.PathPrefix("/").Handler(ui.Handler())

	log.Info().Str("address", addr).Msg("Site is running")

	return srv.ListenAndServe()
}
