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

package remote

type Provider interface {
	Name() string

	Port() int

	Env() map[string]string

	ConnectPath(token string) string
}

type Providers struct{ m map[string]Provider }

func NewProviders(ps ...Provider) *Providers {
	r := &Providers{m: map[string]Provider{}}
	for _, p := range ps {
		r.m[p.Name()] = p
	}
	return r
}

func (r *Providers) Get(name string) (Provider, bool) {
	p, ok := r.m[name]
	return p, ok
}

type KasmVNC struct{}

func (KasmVNC) Name() string { return "kasmvnc" }
func (KasmVNC) Port() int    { return 6901 }
func (KasmVNC) Env() map[string]string {
	return map[string]string{"DOCKFORGE_REMOTE_PROVIDER": "kasmvnc", "DOCKFORGE_REMOTE_PORT": "6901"}
}
func (KasmVNC) ConnectPath(token string) string {
	base := "remote/" + token
	return "/" + base + "/?path=" + base + "/websockify"
}
