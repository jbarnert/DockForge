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
	"errors"
	"testing"
)

var limits = Limits{CPUMilli: 4000, MemoryMiB: 8192, DiskGiB: 50}

func TestStoppedWorkspacesOnlyCountDisk(t *testing.T) {
	existing := []Entry{
		{Resources: Resources{CPUMilli: 4000, MemoryMiB: 8192, DiskGiB: 20}, HoldsCompute: false},
	}
	u := Compute(existing)
	if u.CPUMilli != 0 || u.MemoryMiB != 0 || u.DiskGiB != 20 {
		t.Fatalf("unexpected usage: %+v", u)
	}

	if err := CheckCreate(limits, existing, Resources{CPUMilli: 4000, MemoryMiB: 8192, DiskGiB: 20}, true); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestRunningWorkspacesCountCompute(t *testing.T) {
	existing := []Entry{
		{Resources: Resources{CPUMilli: 3000, MemoryMiB: 4096, DiskGiB: 10}, HoldsCompute: true},
	}
	err := CheckCreate(limits, existing, Resources{CPUMilli: 2000, MemoryMiB: 1024, DiskGiB: 10}, true)
	var ex *ExceededError
	if !errors.As(err, &ex) || ex.Resource != "cpu" {
		t.Fatalf("want cpu exceeded, got %v", err)
	}

	if err := CheckCreate(limits, existing, Resources{CPUMilli: 2000, MemoryMiB: 1024, DiskGiB: 10}, false); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestDiskCountsForAll(t *testing.T) {
	existing := []Entry{{Resources: Resources{CPUMilli: 1000, MemoryMiB: 1024, DiskGiB: 45}}}
	err := CheckCreate(limits, existing, Resources{CPUMilli: 1000, MemoryMiB: 1024, DiskGiB: 10}, false)
	var ex *ExceededError
	if !errors.As(err, &ex) || ex.Resource != "disk" {
		t.Fatalf("want disk exceeded, got %v", err)
	}
}

func TestCheckStart(t *testing.T) {
	ws := Resources{CPUMilli: 2000, MemoryMiB: 4096, DiskGiB: 10}
	existing := []Entry{
		{Resources: ws},
		{Resources: Resources{CPUMilli: 3000, MemoryMiB: 1024, DiskGiB: 10}, HoldsCompute: true},
	}
	if err := CheckStart(limits, existing, ws); err == nil {
		t.Fatal("expected cpu limit violation")
	}
}
