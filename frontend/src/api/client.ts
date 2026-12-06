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

import type { CatalogImage, Connection, QuotaInfo, Resources, User, Workspace } from "./types";

const TOKEN_KEY = "dockforge.token";

let token: string | null = safeGet();

function safeGet(): string | null {
  try {
    return localStorage.getItem(TOKEN_KEY);
  } catch {
    return null;
  }
}

export function setToken(t: string | null): void {
  token = t;
  try {
    if (t) localStorage.setItem(TOKEN_KEY, t);
    else localStorage.removeItem(TOKEN_KEY);
  } catch {

  }
}

export const hasToken = (): boolean => token !== null;

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body) headers.set("Content-Type", "application/json");
  if (token) headers.set("Authorization", `Bearer ${token}`);

  const res = await fetch(`/api/v1${path}`, { ...init, headers });
  if (res.status === 204) return undefined as T;
  const data = await res.json().catch(() => null);
  if (!res.ok) {
    if (res.status === 401) setToken(null);
    throw new ApiError(res.status, data?.error?.code ?? "unknown", data?.error?.message ?? res.statusText);
  }
  return data as T;
}

export const api = {
  login: (username: string, password: string) =>
    request<{ token: string; user: User }>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ username, password }),
    }),
  me: () => request<User>("/me"),
  quota: () => request<QuotaInfo>("/me/quota"),
  catalog: () => request<{ items: CatalogImage[] }>("/catalog").then((r) => r.items),
  workspaces: () => request<{ items: Workspace[] }>("/workspaces").then((r) => r.items),
  createWorkspace: (body: { name: string; imageId: string; resources: Resources; start: boolean }) =>
    request<Workspace>("/workspaces", { method: "POST", body: JSON.stringify(body) }),
  start: (id: string) => request<Workspace>(`/workspaces/${id}/start`, { method: "POST" }),
  stop: (id: string) => request<Workspace>(`/workspaces/${id}/stop`, { method: "POST" }),
  remove: (id: string, purge: boolean) =>
    request<void>(`/workspaces/${id}?purge=${purge}`, { method: "DELETE" }),
  connect: (id: string) => request<Connection>(`/workspaces/${id}/connect`, { method: "POST" }),
};
