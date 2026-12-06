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

import { useEffect, useState } from "react";
import { api } from "../api/client";
import type { CatalogImage, Resources } from "../api/types";

interface Props {
  open: boolean;
  onClose: () => void;
  onCreated: () => void;
}

export function CreateWorkspaceDialog({ open, onClose, onCreated }: Props) {
  const [images, setImages] = useState<CatalogImage[]>([]);
  const [imageId, setImageId] = useState("");
  const [name, setName] = useState("");
  const [res, setRes] = useState<Resources>({ cpuMilli: 2000, memoryMiB: 4096, diskGiB: 20 });
  const [start, setStart] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    api.catalog().then((items) => {
      setImages(items);
      if (items[0]) select(items[0]);
    }).catch((e: Error) => setError(e.message));
  }, [open]);

  function select(img: CatalogImage) {
    setImageId(img.id);
    setRes(img.defaults);
  }

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      await api.createWorkspace({ name, imageId, resources: res, start });
      setName("");
      onCreated();
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unexpected error");
    } finally {
      setBusy(false);
    }
  }

  if (!open) return null;

  const field = "w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm outline-none focus:border-indigo-500";
  const num = (key: keyof Resources, step: number) => (
    <input
      type="number"
      min={step}
      step={step}
      className={field}
      value={res[key]}
      onChange={(e) => setRes({ ...res, [key]: Number(e.target.value) })}
    />
  );

  return (
    <div className="fixed inset-0 z-10 flex items-center justify-center bg-black/60 p-4" onClick={onClose}>
      <form
        onSubmit={submit}
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-lg space-y-5 rounded-2xl border border-slate-800 bg-slate-900 p-6"
      >
        <h2 className="text-lg font-semibold">New workspace</h2>

        <div className="grid gap-2">
          {images.map((img) => (
            <button
              type="button"
              key={img.id}
              onClick={() => select(img)}
              className={`rounded-xl border p-3 text-left transition ${
                img.id === imageId ? "border-indigo-500 bg-indigo-500/10" : "border-slate-800 hover:border-slate-700"
              }`}
            >
              <div className="font-medium">{img.name}</div>
              <div className="text-xs text-slate-400">{img.description}</div>
            </button>
          ))}
        </div>

        <label className="block text-sm">
          <span className="mb-1 block text-slate-400">Name</span>
          <input required className={field} value={name} onChange={(e) => setName(e.target.value)} placeholder="my-workspace" />
        </label>

        <div className="grid grid-cols-3 gap-3 text-sm">
          <label>
            <span className="mb-1 block text-slate-400">CPU (milli)</span>
            {num("cpuMilli", 500)}
          </label>
          <label>
            <span className="mb-1 block text-slate-400">RAM (MiB)</span>
            {num("memoryMiB", 512)}
          </label>
          <label>
            <span className="mb-1 block text-slate-400">Disk (GiB)</span>
            {num("diskGiB", 1)}
          </label>
        </div>

        <label className="flex items-center gap-2 text-sm text-slate-300">
          <input type="checkbox" checked={start} onChange={(e) => setStart(e.target.checked)} />
          Start immediately
        </label>

        {error && <p className="text-sm text-rose-400">{error}</p>}

        <div className="flex justify-end gap-2">
          <button type="button" onClick={onClose} className="rounded-lg px-4 py-2 text-sm text-slate-300 hover:bg-slate-800">
            Cancel
          </button>
          <button
            disabled={busy || !imageId}
            className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium hover:bg-indigo-500 disabled:opacity-50"
          >
            {busy ? "Creating..." : "Create"}
          </button>
        </div>
      </form>
    </div>
  );
}
