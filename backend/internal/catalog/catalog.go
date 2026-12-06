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

package catalog

import "github.com/dockforge/dockforge/backend/internal/quota"

type Image struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Description    string          `json:"description"`
	Icon           string          `json:"icon"`
	Tags           []string        `json:"tags"`
	Defaults       quota.Resources `json:"defaults"`
	Ref            string          `json:"-"`
	RemoteProvider string          `json:"-"`
}

type Service struct{ images []Image }

func NewService(images []Image) *Service {
	if images == nil {
		images = Default()
	}
	return &Service{images: images}
}

func (s *Service) List() []Image { return append([]Image(nil), s.images...) }

func (s *Service) Get(id string) (Image, bool) {
	for _, i := range s.images {
		if i.ID == id {
			return i, true
		}
	}
	return Image{}, false
}

func Default() []Image {
	return []Image{
		{
			ID:             "ubuntu-xfce",
			Name:           "Ubuntu Desktop (XFCE)",
			Description:    "Ubuntu 22.04 with a lightweight XFCE desktop, sudo and common tools.",
			Icon:           "ubuntu",
			Tags:           []string{"desktop", "ubuntu"},
			Defaults:       quota.Resources{CPUMilli: 2000, MemoryMiB: 4096, DiskGiB: 20},
			Ref:            "ghcr.io/dockforge/desktop-ubuntu-xfce:latest",
			RemoteProvider: "kasmvnc",
		},
	}
}
