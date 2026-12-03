package controllers

import (
	"goth/internal/models"
	copysvc "goth/internal/services/copy"
)

type CopyController struct {
	svc copysvc.Service
}

func NewCopyController(svc copysvc.Service) *CopyController {
	return &CopyController{svc}
}

func (cc *CopyController) Enqueue(name string) error {
	return cc.svc.Enqueue(name)
}

func (cc *CopyController) Cancel(id string) error {
	return cc.svc.Cancel(id)
}

func (cc *CopyController) Clear() {
	cc.svc.Clear()
}

func (cc *CopyController) Snapshot() models.QueueSnapshot {
	return cc.svc.Snapshot()
}

func (cc *CopyController) Subscribe() (<-chan models.QueueSnapshot, func()) {
	return cc.svc.Subscribe()
}
