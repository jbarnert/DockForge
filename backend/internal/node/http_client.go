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

package node

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/jbarnert/DockForge/backend/internal/agentapi"
)

type HTTPClient struct {
	base  *url.URL
	token string
	hc    *http.Client
}

func NewHTTPClient(baseURL, token string) (*HTTPClient, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("node: parse agent url: %w", err)
	}
	return &HTTPClient{base: u, token: token, hc: &http.Client{Timeout: 5 * time.Minute}}, nil
}

func (c *HTTPClient) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	p, query, _ := strings.Cut(path, "?")
	u := c.base.JoinPath(p)
	u.RawQuery = query
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("node: agent request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("node: agent returned %d: %s", resp.StatusCode, bytes.TrimSpace(msg))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func (c *HTTPClient) Create(ctx context.Context, req agentapi.CreateRequest) (agentapi.WorkspaceInfo, error) {
	var out agentapi.WorkspaceInfo
	err := c.do(ctx, http.MethodPost, "/v1/workspaces", req, &out)
	return out, err
}

func (c *HTTPClient) Start(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodPost, "/v1/workspaces/"+id+"/start", nil, nil)
}

func (c *HTTPClient) Stop(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodPost, "/v1/workspaces/"+id+"/stop", nil, nil)
}

func (c *HTTPClient) Delete(ctx context.Context, id string, purge bool) error {
	p := "/v1/workspaces/" + id
	if purge {
		p += "?purge=true"
	}
	return c.do(ctx, http.MethodDelete, p, nil, nil)
}

func (c *HTTPClient) Inspect(ctx context.Context, id string) (agentapi.WorkspaceInfo, error) {
	var out agentapi.WorkspaceInfo
	err := c.do(ctx, http.MethodGet, "/v1/workspaces/"+id, nil, &out)
	return out, err
}

func (c *HTTPClient) List(ctx context.Context) ([]agentapi.WorkspaceInfo, error) {
	var out agentapi.ListResponse
	if err := c.do(ctx, http.MethodGet, "/v1/workspaces", nil, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

func (c *HTTPClient) ProxyHandler(workspaceID string) http.Handler {
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			inPath := pr.In.URL.Path
			pr.SetURL(c.base)
			pr.Out.URL.Path = "/v1/workspaces/" + workspaceID + "/proxy" + inPath
			pr.Out.URL.RawPath = ""
			pr.Out.Header.Set("Authorization", "Bearer "+c.token)
			pr.Out.Header.Del("Cookie")
		},
	}
}
