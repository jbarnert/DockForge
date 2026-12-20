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
	"fmt"
	"time"

	"github.com/jbarnert/DockForge/backend/internal/node"
)

type Orphan struct {
	NodeID      string `json:"nodeId"`
	WorkspaceID string `json:"workspaceId"`
	OwnerID     string `json:"ownerId"`
	State       string `json:"state"`
}

func (s *Service) Reconcile(ctx context.Context) error {
	all, err := s.store.List(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, w := range all {
		client, ok := s.nodes.Get(w.NodeID)
		if !ok {
			errs = append(errs, fmt.Errorf("workspace %s: unknown node %q", w.ID, w.NodeID))
			continue
		}
		if err := s.reconcileOne(ctx, client, w.OwnerID, w.ID); err != nil {
			errs = append(errs, fmt.Errorf("workspace %s: %w", w.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (s *Service) reconcileOne(ctx context.Context, client node.Client, ownerID, id string) error {
	unlock := s.lock(ownerID)
	defer unlock()

	w, err := s.store.Get(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	info, err := client.Inspect(ctx, id)
	if err != nil {
		return err
	}

	next := w
	switch info.State {
	case "running":
		next.Status, next.StatusMessage = StatusRunning, ""
	case "stopped":
		next.Status, next.StatusMessage = StatusStopped, ""
	case "missing":
		if w.Status == StatusDeleting {
			s.log.Info("workspace removal completed", "workspace", id)
			return s.store.Delete(ctx, id)
		}
		if w.Status == StatusError {
			return nil
		}
		next.Status, next.StatusMessage = StatusError, "container not found on node"
	default:
		return nil
	}
	if next.Status == w.Status && next.StatusMessage == w.StatusMessage {
		return nil
	}
	s.log.Info("workspace state corrected", "workspace", id, "from", w.Status, "to", next.Status)
	next.UpdatedAt = time.Now().UTC()
	return s.store.Update(ctx, next)
}

func (s *Service) RunReconciler(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.Reconcile(ctx); err != nil {
				s.log.Warn("reconcile failed", "err", err)
			}
		}
	}
}

func (s *Service) Orphans(ctx context.Context) ([]Orphan, error) {
	all, err := s.store.List(ctx)
	if err != nil {
		return nil, err
	}
	known := make(map[string]bool, len(all))
	for _, w := range all {
		known[w.ID] = true
	}
	orphans := []Orphan{}
	var errs []error
	for _, nodeID := range s.nodes.IDs() {
		client, ok := s.nodes.Get(nodeID)
		if !ok {
			continue
		}
		infos, err := client.List(ctx)
		if err != nil {
			errs = append(errs, fmt.Errorf("node %s: %w", nodeID, err))
			continue
		}
		for _, info := range infos {
			if !known[info.WorkspaceID] {
				orphans = append(orphans, Orphan{NodeID: nodeID, WorkspaceID: info.WorkspaceID, OwnerID: info.OwnerID, State: info.State})
			}
		}
	}
	return orphans, errors.Join(errs...)
}
