package api

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"strings"
	"ttsu-server/src/config"
	"ttsu-server/src/database"

	"github.com/vinovest/sqlx"
)

func (this *TsuApi) UploadFile(w http.ResponseWriter, r *http.Request) {

	userID, ok := UserIDFromContext(r.Context())

	if !ok {
		Unauthorized(w)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, config.MaxUploadSize)

	if err := r.ParseMultipartForm(config.FormMemorySize); err != nil {
		Done(w, http.StatusBadRequest, "failed to parse multipart form data")
		return
	}

	form := r.MultipartForm

	var name []string = form.Value["name"]
	var fileID []string = form.Value["id"]
	var parentID []string = form.Value["parent"]

	if len(name) != 1 {
		Done(w, http.StatusBadRequest, "expected exactly 1 name")
		return
	}

	fileName := strings.TrimSpace(name[0])

	if fileName == "" {
		Done(w, http.StatusBadRequest, "name must not be empty")
		return
	}

	if len(fileID) == 1 {

		id, err := database.StringToNodeID(fileID[0])

		if err != nil {
			Done(w, http.StatusBadRequest, "invalid file ID")
			return
		}

		this.doUpdateExistingFile(w, r, userID, id, fileName, form)

	} else if len(parentID) == 1 {

		id, err := database.StringToNodeID(parentID[0])

		if err != nil {
			Done(w, http.StatusBadRequest, "invalid parent ID")
			return
		}

		this.doUploadNewFile(w, r, userID, id, fileName, form)

	} else {
		Done(w, http.StatusBadRequest, "expected id or parent")
	}
}

func (this *TsuApi) doUploadNewFile(w http.ResponseWriter, r *http.Request, userID, parentID int64, name string, form *multipart.Form) {

	data := form.File["data"]

	if len(data) != 1 {
		Done(w, http.StatusBadRequest, "expected data for new file")
		return
	}

	tempPath, err := writeTempFile(data[0])

	if err != nil {
		Done(w, http.StatusInternalServerError, "error writing temp file")
		return
	}

	defer os.Remove(tempPath)

	finalPath, err := generateFinalPath()

	if err != nil {
		Done(w, http.StatusInternalServerError, "error generating file path")
		return
	}

	node := database.NodeTable{
		UserID: userID,
		Name:   name,
		Path:   finalPath,
	}

	err = this.SqliteDb.Transact(r.Context(), func(ctx context.Context, tx sqlx.Queryable) error {

		if parentID != database.RootNodeID {

			var parent database.NodeTable

			if err := this.SqliteDb.LoadNodeByID(ctx, tx, userID, parentID, &parent); err != nil {
				return err
			}

			node.ParentID = &parent.ID
		}

		if err := this.SqliteDb.AddNode(ctx, tx, &node); err != nil {
			return err
		}

		// Rename inside the transaction: failure here rolls back the DB insert.
		return os.Rename(tempPath, finalPath)
	})

	if errors.Is(err, sql.ErrNoRows) {
		Done(w, http.StatusNotFound, "parent folder not found")
		return
	}

	if err != nil {
		Done(w, http.StatusInternalServerError, "error saving file")
		return
	}

	WriteJson(w, node)
}

func (this *TsuApi) doUpdateExistingFile(w http.ResponseWriter, r *http.Request, userID, fileID int64, name string, form *multipart.Form) {

	data := form.File["data"]

	var tempPath string

	if len(data) == 1 {

		var err error

		tempPath, err = writeTempFile(data[0])

		if err != nil {
			Done(w, http.StatusInternalServerError, "error writing temp file")
			return
		}

		defer os.Remove(tempPath)
	}

	var node database.NodeTable

	err := this.SqliteDb.Transact(r.Context(), func(ctx context.Context, tx sqlx.Queryable) error {

		if err := this.SqliteDb.LoadNodeByID(ctx, tx, userID, fileID, &node); err != nil {
			return err
		}

		node.Name = name

		if err := this.SqliteDb.UpdateNode(ctx, tx, &node); err != nil {
			return err
		}

		if tempPath != "" {
			// Rename inside the transaction: failure here rolls back the DB update.
			return os.Rename(tempPath, node.Path)
		}

		return nil
	})

	if errors.Is(err, sql.ErrNoRows) {
		Done(w, http.StatusNotFound, "file not found")
		return
	}

	if err != nil {
		Done(w, http.StatusInternalServerError, "error updating file")
		return
	}

	WriteJson(w, node)
}

// writeTempFile writes the multipart file to a temp file and returns its path.
// The caller is responsible for removing the temp file.
func writeTempFile(fileHeader *multipart.FileHeader) (string, error) {

	reader, err := fileHeader.Open()

	if err != nil {
		return "", err
	}

	defer reader.Close()

	f, err := os.CreateTemp(config.TempFolder, "ttsu_tmp*")

	if err != nil {
		return "", err
	}

	defer f.Close()

	if _, err := io.Copy(f, reader); err != nil {
		os.Remove(f.Name())
		return "", err
	}

	return f.Name(), nil
}

// generateFinalPath generates a random file path under StorageFolder, creating
// the two-character prefix directory if needed.
func generateFinalPath() (string, error) {

	var data [16]byte

	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}

	filename := hex.EncodeToString(data[:])
	folder := path.Join(config.StorageFolder, filename[0:2])

	if err := os.MkdirAll(folder, 0700); err != nil {
		return "", err
	}

	return path.Join(folder, filename), nil
}
