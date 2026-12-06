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

package quota

import (
	"fmt"
	"sync"
)

type Resources struct {
	CPUMilli  int `json:"cpuMilli"`
	MemoryMiB int `json:"memoryMiB"`
	DiskGiB   int `json:"diskGiB"`
}

func (r Resources) IsZero() bool { return r == Resources{} }

func (r Resources) Valid() bool { return r.CPUMilli > 0 && r.MemoryMiB > 0 && r.DiskGiB > 0 }

type Limits = Resources

type Entry struct {
	Resources
	HoldsCompute bool
}

type Usage = Resources

func Compute(entries []Entry) Usage {
	var u Usage
	for _, e := range entries {
		u.DiskGiB += e.DiskGiB
		if e.HoldsCompute {
			u.CPUMilli += e.CPUMilli
			u.MemoryMiB += e.MemoryMiB
		}
	}
	return u
}

type ExceededError struct {
	Resource  string
	Limit     int
	Used      int
	Requested int
}

func (e *ExceededError) Error() string {
	return fmt.Sprintf("quota exceeded for %s: limit %d, used %d, requested %d", e.Resource, e.Limit, e.Used, e.Requested)
}

func check(l Limits, used Usage, addCPU, addMem, addDisk int) error {
	switch {
	case used.CPUMilli+addCPU > l.CPUMilli:
		return &ExceededError{"cpu", l.CPUMilli, used.CPUMilli, addCPU}
	case used.MemoryMiB+addMem > l.MemoryMiB:
		return &ExceededError{"memory", l.MemoryMiB, used.MemoryMiB, addMem}
	case used.DiskGiB+addDisk > l.DiskGiB:
		return &ExceededError{"disk", l.DiskGiB, used.DiskGiB, addDisk}
	}
	return nil
}

func CheckCreate(l Limits, existing []Entry, res Resources, start bool) error {
	cpu, mem := 0, 0
	if start {
		cpu, mem = res.CPUMilli, res.MemoryMiB
	}
	return check(l, Compute(existing), cpu, mem, res.DiskGiB)
}

func CheckStart(l Limits, existing []Entry, res Resources) error {
	return check(l, Compute(existing), res.CPUMilli, res.MemoryMiB, 0)
}

type Service struct {
	defaults Limits
	mu       sync.RWMutex
	override map[string]Limits
}

func NewService(defaults Limits) *Service {
	return &Service{defaults: defaults, override: map[string]Limits{}}
}

func (s *Service) LimitsFor(userID string) Limits {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if l, ok := s.override[userID]; ok {
		return l
	}
	return s.defaults
}

func (s *Service) SetLimits(userID string, l Limits) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.override[userID] = l
}
