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

import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client";
import type { QuotaInfo, User, Workspace } from "../api/types";
import { CreateWorkspaceDialog } from "../components/CreateWorkspaceDialog";
import { QuotaBar } from "../components/QuotaBar";
import { WorkspaceCard } from "../components/WorkspaceCard";
import { formatCpu, formatDisk, formatMem } from "../lib/format";

interface Props {
  user: User;
  onLogout: () => void;
}

export function WorkspacesPage({ user, onLogout }: Props) {
  const [items, setItems] = useState<Workspace[]>([]);
  const [quota, setQuota] = useState<QuotaInfo | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);

  const refresh = useCallback(async () => {
    try {
      const [ws, q] = await Promise.all([api.workspaces(), api.quota()]);
      setItems(ws);
      setQuota(q);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load");
    }
  }, []);

  useEffect(() => {
    void refresh();
    const t = setInterval(() => void refresh(), 5000);
    return () => clearInterval(t);
  }, [refresh]);

  return (
    <div className="mx-auto max-w-5xl p-6">
      <header className="mb-8 flex items-center justify-between">
        <h1 className="text-xl font-bold tracking-tight">DockForge</h1>
        <div className="flex items-center gap-4 text-sm text-slate-400">
          <span>{user.username}</span>
          <button onClick={onLogout} className="hover:text-slate-200">
            Sign out
          </button>
        </div>
      </header>

      {quota && (
        <section className="mb-8 flex flex-wrap gap-6 rounded-2xl border border-slate-800 bg-slate-900/60 p-5">
          <QuotaBar label="CPU (running)" used={quota.usage.cpuMilli} limit={quota.limits.cpuMilli} format={formatCpu} />
          <QuotaBar label="RAM (running)" used={quota.usage.memoryMiB} limit={quota.limits.memoryMiB} format={formatMem} />
          <QuotaBar label="Disk (all)" used={quota.usage.diskGiB} limit={quota.limits.diskGiB} format={formatDisk} />
        </section>
      )}

      {error && (
        <p className="mb-4 rounded-lg bg-rose-500/10 p-3 text-sm text-rose-400" onClick={() => setError(null)}>
          {error}
        </p>
      )}

      <div className="mb-4 flex items-center justify-between">
        <h2 className="font-semibold">Workspaces</h2>
        <button onClick={() => setCreating(true)} className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium hover:bg-indigo-500">
          New workspace
        </button>
      </div>

      {items.length === 0 ? (
        <p className="rounded-2xl border border-dashed border-slate-800 p-10 text-center text-slate-500">
          No workspaces yet. Create your first one.
        </p>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {items.map((w) => (
            <WorkspaceCard key={w.id} workspace={w} onChanged={() => void refresh()} onError={setError} />
          ))}
        </div>
      )}

      <CreateWorkspaceDialog open={creating} onClose={() => setCreating(false)} onCreated={() => void refresh()} />
    </div>
  );
}
