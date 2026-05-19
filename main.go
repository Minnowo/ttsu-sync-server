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

func seedFakeData(ctx context.Context, db *sqlite.SqliteDatabase) error {

	alice := &database.UserTable{Name: "alice", Password: []byte("password")}
	bob := &database.UserTable{Name: "bob", Password: []byte("password")}

	q := db.Sqlx()

	if err := db.AddUser(ctx, q, alice); err != nil {
		return err
	}

	if err := db.AddUser(ctx, q, bob); err != nil {
		return err
	}

	documents := &database.NodeTable{UserID: alice.ID, Name: "documents"}
	if err := db.AddNode(ctx, q, documents); err != nil {
		return err
	}

	report := &database.NodeTable{UserID: alice.ID, ParentID: &documents.ID, Name: "report.pdf", Path: "./data/ab/abcdef01"}
	notes := &database.NodeTable{UserID: alice.ID, ParentID: &documents.ID, Name: "notes.txt", Path: "./data/cd/cdef0123"}

	if err := db.AddNode(ctx, q, report); err != nil {
		return err
	}

	if err := db.AddNode(ctx, q, notes); err != nil {
		return err
	}

	photos := &database.NodeTable{UserID: bob.ID, Name: "photos"}
	if err := db.AddNode(ctx, q, photos); err != nil {
		return err
	}

	holiday := &database.NodeTable{UserID: bob.ID, ParentID: &photos.ID, Name: "holiday.jpg", Path: "./data/ef/ef012345"}
	if err := db.AddNode(ctx, q, holiday); err != nil {
		return err
	}

	return nil
}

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

	tsu := &api.TsuApi{
		SqliteDb: db,
	}

	// if err := seedFakeData(context.Background(), db); err != nil {
	// 	log.Fatal().Err(err).Msg("Could not seed fake data")
	// 	return
	// }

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
