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

import { useState } from "react";
import { api } from "../api/client";
import type { Workspace, WorkspaceStatus } from "../api/types";
import { formatCpu, formatDisk, formatMem } from "../lib/format";

const statusStyle: Record<WorkspaceStatus, string> = {
  running: "bg-emerald-500/15 text-emerald-400",
  stopped: "bg-slate-500/15 text-slate-400",
  starting: "bg-amber-500/15 text-amber-400",
  stopping: "bg-amber-500/15 text-amber-400",
  creating: "bg-amber-500/15 text-amber-400",
  deleting: "bg-amber-500/15 text-amber-400",
  error: "bg-rose-500/15 text-rose-400",
};

interface Props {
  workspace: Workspace;
  onChanged: () => void;
  onError: (message: string) => void;
}

export function WorkspaceCard({ workspace: w, onChanged, onError }: Props) {
  const [busy, setBusy] = useState(false);

  async function run(fn: () => Promise<unknown>) {
    setBusy(true);
    try {
      await fn();
    } catch (e) {
      onError(e instanceof Error ? e.message : "Unexpected error");
    } finally {
      setBusy(false);
      onChanged();
    }
  }

  const connect = () =>
    run(async () => {
      const c = await api.connect(w.id);
      window.open(c.url, "_blank", "noopener");
    });

  const remove = () => {
    if (!confirm(`Delete "${w.name}"? Its home volume will be deleted too.`)) return;
    void run(() => api.remove(w.id, true));
  };

  const btn = "rounded-lg px-3 py-1.5 text-sm font-medium transition disabled:opacity-50";

  return (
    <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h3 className="font-semibold">{w.name}</h3>
          <p className="text-xs text-slate-500">{w.imageId}</p>
        </div>
        <span className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${statusStyle[w.status]}`}>
          {w.status}
        </span>
      </div>

      <p className="mt-3 text-sm text-slate-400">
        {formatCpu(w.resources.cpuMilli)} | {formatMem(w.resources.memoryMiB)} | {formatDisk(w.resources.diskGiB)}
      </p>
      {w.statusMessage && <p className="mt-2 text-xs text-rose-400">{w.statusMessage}</p>}

      <div className="mt-4 flex flex-wrap gap-2">
        {w.status === "running" ? (
          <>
            <button disabled={busy} onClick={connect} className={`${btn} bg-indigo-600 hover:bg-indigo-500`}>
              Connect
            </button>
            <button disabled={busy} onClick={() => run(() => api.stop(w.id))} className={`${btn} bg-slate-800 hover:bg-slate-700`}>
              Stop
            </button>
          </>
        ) : (
          <button
            disabled={busy || w.status === "starting" || w.status === "creating"}
            onClick={() => run(() => api.start(w.id))}
            className={`${btn} bg-slate-800 hover:bg-slate-700`}
          >
            Start
          </button>
        )}
        <button disabled={busy} onClick={remove} className={`${btn} ml-auto text-rose-400 hover:bg-rose-500/10`}>
          Delete
        </button>
      </div>
    </div>
  );
}
