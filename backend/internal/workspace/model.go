// Copyright 2026 The DockForge Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: Apache-2.0

package workspace

import (
	"context"
	"errors"
	"time"

	"github.com/jbarnert/DockForge/backend/internal/quota"
)

type Status string

const (
	StatusCreating Status = "creating"
	StatusStopped  Status = "stopped"
	StatusStarting Status = "starting"
	StatusRunning  Status = "running"
	StatusStopping Status = "stopping"
	StatusDeleting Status = "deleting"
	StatusError    Status = "error"
)

type Workspace struct {
	ID            string          `json:"id"`
	OwnerID       string          `json:"ownerId"`
	Name          string          `json:"name"`
	ImageID       string          `json:"imageId"`
	NodeID        string          `json:"nodeId"`
	Resources     quota.Resources `json:"resources"`
	Status        Status          `json:"status"`
	StatusMessage string          `json:"statusMessage,omitempty"`
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

func (w Workspace) HoldsCompute() bool {
	switch w.Status {
	case StatusStarting, StatusRunning, StatusStopping:
		return true
	}
	return false
}

var (
	ErrNotFound = errors.New("workspace: not found")
	ErrInvalid  = errors.New("workspace: invalid request")
	ErrConflict = errors.New("workspace: operation not allowed in current state")
)

type Store interface {
	Create(ctx context.Context, w Workspace) error
	Get(ctx context.Context, id string) (Workspace, error)
	Update(ctx context.Context, w Workspace) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]Workspace, error)
	ListByOwner(ctx context.Context, ownerID string) ([]Workspace, error)
}
