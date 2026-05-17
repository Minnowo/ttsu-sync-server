package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"ttsu-server/src/api"
	"ttsu-server/src/config"
	"ttsu-server/src/database"
	"ttsu-server/src/database/sqlite"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
	bolt "go.etcd.io/bbolt"
)

func main() {

	os.MkdirAll(config.StorageFolder, 0755)
	os.MkdirAll(config.TempFolder, 0755)

	port := 8080
	bindAddr := "0.0.0.0"

	var addr = fmt.Sprintf("%s:%d", bindAddr, port)

	r := mux.NewRouter()
	r.Use(api.LoggingMiddleware(log.Logger))
	r.Use(api.Cors)
	r.Use(api.BasicAuth("tsu", "tsu", "Ttsu Sync Server"))

	srv := &http.Server{
		Handler:        r,
		Addr:           addr,
		WriteTimeout:   15 * time.Second,
		ReadTimeout:    15 * time.Second,
		MaxHeaderBytes: 2 * 1024,
	}

	db, err := sqlite.OpenSqliteDatabase(context.Background(), "metadata.sqlite")

	if err != nil {
		log.Fatal().Err(err).Msg("Could not open database")
		return
	} else {
		defer db.Close()
	}

	if err := db.Migrate(context.Background()); err != nil {
		log.Fatal().Err(err).Msg("Could not open database")
		return
	}

	boltDb, err := bolt.Open("metadata.db", 0600, nil)

	if err != nil {
		log.Fatal().Err(err).Msg("Could not open database")
		return
	} else {
		defer boltDb.Close()
	}

	tsuDB, err := database.NewTsuDB(boltDb)

	if err != nil {
		log.Fatal().Err(err).Msg("Could not open bolt")
		return
	}

	tsu := &api.TsuApi{
		Db: tsuDB,
	}

	r.HandleFunc("/debug", tsu.Debug)
	r.HandleFunc("/file", tsu.UploadFile)
	r.HandleFunc("/file/{fileId}", tsu.ReadFileData)
	r.HandleFunc("/folder", tsu.CreateFolder)
	r.HandleFunc("/delete/{id}", tsu.DeletePath)
	r.HandleFunc("/list/{folderId}", tsu.ListDirectoryFiles)

	log.Info().Str("address", addr).Msg("Site is running")

	err = srv.ListenAndServe()

	log.Fatal().Err(err).Msg("done")

}
