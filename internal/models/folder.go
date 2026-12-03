package models

const (
	FolderStatusToSave = "tosave"
	FolderStatusSaved  = "saved"
)

type Folder struct {
	Name   string `json:"name"`
	Status string `json:"status,omitempty"`
	Synced bool   `json:"synced,omitempty"`
}
