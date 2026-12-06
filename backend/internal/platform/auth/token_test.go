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

package auth

import (
	"testing"
	"time"
)

func TestSignVerify(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	now := time.Now()
	tok := s.Sign(Claims{Subject: "u1", Scope: ScopeSession, Expires: now.Add(time.Minute).Unix()})

	if c, err := s.Verify(tok, ScopeSession, now); err != nil || c.Subject != "u1" {
		t.Fatalf("valid token rejected: %v", err)
	}
	if _, err := s.Verify(tok, ScopeRemote, now); err == nil {
		t.Fatal("wrong scope accepted")
	}
	if _, err := s.Verify(tok, ScopeSession, now.Add(2*time.Minute)); err != ErrExpiredToken {
		t.Fatalf("expired token: got %v", err)
	}
	if _, err := s.Verify(tok+"x", ScopeSession, now); err == nil {
		t.Fatal("tampered token accepted")
	}
}
