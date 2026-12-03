package controllers

import (
	"goth/internal/config"
	"goth/internal/models"
	repo "goth/internal/repositories/fs"
)

type FileController struct {
	srcRoot  string
	destRoot string
	fs       repo.FS
}

func NewFileController(pair config.PairConfig) *FileController {
	return &FileController{
		srcRoot:  pair.SrcFolder,
		destRoot: pair.DestFolder,
		fs:       repo.New(),
	}
}

func (fc *FileController) ListSource() ([]models.Folder, error) {
	source, err := fc.fs.ListFolders(fc.srcRoot)
	if err != nil {
		return nil, err
	}

	dest, err := fc.fs.ListFolders(fc.destRoot)
	if err != nil {
		return nil, err
	}

	inDest := make(map[string]bool, len(dest))
	for _, folder := range dest {
		inDest[folder.Name] = true
	}
	for i := range source {
		source[i].Synced = inDest[source[i].Name]
	}

	return source, nil
}

func (fc *FileController) ListDest() ([]models.Folder, error) {
	return fc.fs.ListFolders(fc.destRoot)
}

func (fc *FileController) FolderStatus(folder string) (string, error) {
	return fc.fs.FolderStatus(fc.srcRoot, folder)
}

func (fc *FileController) SetStatus(folder, status string) error {
	return fc.fs.SetFolderStatus(fc.srcRoot, folder, status)
}
