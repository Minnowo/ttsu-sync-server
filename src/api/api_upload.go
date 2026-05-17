package api

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"strings"
	"ttsu-server/src/config"
	"ttsu-server/src/database"
)

func (this *TsuApi) UploadFile(w http.ResponseWriter, r *http.Request) {

	r.Body = http.MaxBytesReader(w, r.Body, config.MaxUploadSize)

	if err := r.ParseMultipartForm(config.FormMemorySize); err != nil {
		Done(w, http.StatusBadRequest, "Failed to parse multipart form data")
		return
	}

	var err error
	var nodeId database.NodeID
	var fileName string
	var isExistingFile bool

	form := r.MultipartForm

	var name []string = form.Value["name"]
	var fileID []string = form.Value["id"]
	var parentID []string = form.Value["parent"]

	if len(name) != 1 {
		Done(w, http.StatusBadRequest, "Expected only 1 name")
		return
	} else {
		fileName = strings.TrimSpace(name[0])

		if fileName == "" {
			Done(w, http.StatusBadRequest, "Expected non-empty name")
			return
		}
	}

	if len(fileID) == 1 {

		isExistingFile = true
		nodeId, err = database.StringToNodeID(fileID[0])

	} else if len(parentID) == 1 {

		isExistingFile = false
		nodeId, err = database.StringToNodeID(parentID[0])

	} else {

		Done(w, http.StatusBadRequest, "Expected id or parent id")
		return
	}

	if err != nil {
		Done(w, http.StatusBadRequest, "Unable to parse valid ID from form data")
		return
	}

	if isExistingFile {
		this.doUpdateExistingFile(w, nodeId, fileName, form)
	} else {
		this.doUploadNewFile(w, nodeId, fileName, form)
	}
}

func (this *TsuApi) doUpdateExistingFile(w http.ResponseWriter, existingFileID database.NodeID, name string, form *multipart.Form) {

	var fileCpy database.TsuNodeData

	err := this.Db.WithNode(existingFileID, func(node *database.TsuNodeData) error {

		node.Name = name
		fileCpy = *node

		data := form.File["data"]

		if len(data) != 1 {
			// no data, just rename file
			return nil
		}

		_, err := doUpload(data[0], node.Path, false)

		return err
	})

	if err != nil {
		if err == database.ErrNodeNotFound {
			Done(w, http.StatusNotFound, "Node with this ID does not exist")
		} else {
			Done(w, http.StatusInternalServerError, "Unknown error while uploading file")
		}
		return
	}

	WriteJson(w, fileCpy)
}

func (this *TsuApi) doUploadNewFile(w http.ResponseWriter, newFileParentID database.NodeID, name string, form *multipart.Form) {

	data := form.File["data"]

	if len(data) != 1 {
		Done(w, http.StatusBadRequest, "Expected data for new file")
		return
	}

	filePath, err := doUpload(data[0], config.StorageFolder, true)

	if err != nil {
		Done(w, http.StatusInternalServerError, "Unknown error while uploading file")
		return
	}

	newFile := database.TsuNodeData{
		Parent: newFileParentID,
		Name:   name,
		Path:   filePath,
	}

	if err := this.Db.AddNode(&newFile); err != nil {
		os.Remove(filePath)
		Done(w, http.StatusInternalServerError, "Unknown error while saving file metadata")
		return
	}

	WriteJson(w, newFile)
}

func doUpload(fileHeader *multipart.FileHeader, writeFilePath string, isWritePathDirectory bool) (string, error) {

	fileReader, err := fileHeader.Open()

	if err != nil {
		return "", err
	} else {
		defer fileReader.Close()
	}

	fileWriter, err := os.CreateTemp(config.TempFolder, "ttsu_tmp*")

	if err != nil {
		return "", err
	} else {
		defer func() {
			fileWriter.Close()
			os.Remove(fileWriter.Name())
		}()
	}

	sha1Hash := sha1.New()
	buffer := make([]byte, 4*1024)
	for {

		n, err := fileReader.Read(buffer)

		if n > 0 {
			fileWriter.Write(buffer[0:n])
			sha1Hash.Write(buffer[0:n])
		}

		if err != nil {

			if err == io.EOF {
				break
			}

			return "", err
		}

		if n == 0 {
			break
		}
	}

	fileWriter.Close()

	finalPath := writeFilePath

	if isWritePathDirectory {

		var data [32]byte
		rand.Read(data[:])

		filename := hex.EncodeToString(data[:])
		folder := path.Join(writeFilePath, filename[0:2])

		if err := os.MkdirAll(folder, 0700); err != nil {
			return "", err
		}

		finalPath = path.Join(folder, filename)
	}

	if err := os.Rename(fileWriter.Name(), finalPath); err != nil {
		return "", err
	}

	return finalPath, nil
}
