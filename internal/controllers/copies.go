package controllers

import (
	"goth/internal/config"
	"goth/internal/models"
	copysvc "goth/internal/services/copy"
)

type CopyController struct {
	svc copysvc.Service
}

func NewCopyController(svc copysvc.Service) *CopyController {
	return &CopyController{svc}
}

func (cc *CopyController) Enqueue(pair config.PairConfig, name string) error {
	return cc.svc.Enqueue(pair.Name, pair.SrcFolder, pair.DestFolder, name)
}

func (cc *CopyController) Cancel(id string) error {
	return cc.svc.Cancel(id)
}

func (cc *CopyController) Snapshot() models.QueueSnapshot {
	return cc.svc.Snapshot()
}

func (cc *CopyController) Subscribe() (<-chan models.QueueSnapshot, func()) {
	return cc.svc.Subscribe()
}
