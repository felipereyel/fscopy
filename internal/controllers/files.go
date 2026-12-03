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

func NewFileController(cfg config.ServerConfigs) *FileController {
	return &FileController{
		srcRoot:  cfg.SrcFolder,
		destRoot: cfg.DestFolder,
		fs:       repo.New(),
	}
}

func (fc *FileController) ListSource() ([]models.Folder, error) {
	return fc.fs.ListFolders(fc.srcRoot)
}

func (fc *FileController) ListDest() ([]models.Folder, error) {
	return fc.fs.ListFolders(fc.destRoot)
}
