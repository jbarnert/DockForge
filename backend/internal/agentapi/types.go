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

package agentapi

type CreateRequest struct {
	WorkspaceID string            `json:"workspaceId"`
	OwnerID     string            `json:"ownerId"`
	Name        string            `json:"name"`
	Image       string            `json:"image"`
	CPUMilli    int               `json:"cpuMilli"`
	MemoryMiB   int               `json:"memoryMiB"`
	DiskGiB     int               `json:"diskGiB"`
	RemotePort  int               `json:"remotePort"`
	Env         map[string]string `json:"env,omitempty"`
}

type WorkspaceInfo struct {
	WorkspaceID string `json:"workspaceId"`
	OwnerID     string `json:"ownerId,omitempty"`
	State       string `json:"state"`
	IP          string `json:"ip,omitempty"`
	RemotePort  int    `json:"remotePort,omitempty"`
}

type ListResponse struct {
	Items []WorkspaceInfo `json:"items"`
}
