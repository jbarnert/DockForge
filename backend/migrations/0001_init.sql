-- Copyright 2026 The DockForge Authors
--
-- Licensed under the Apache License, Version 2.0 (the "License");
-- you may not use this file except in compliance with the License.
-- You may obtain a copy of the License at
--
--     http://www.apache.org/licenses/LICENSE-2.0
--
-- Unless required by applicable law or agreed to in writing, software
-- distributed under the License is distributed on an "AS IS" BASIS,
-- WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
-- See the License for the specific language governing permissions and
-- limitations under the License.
--
-- SPDX-License-Identifier: Apache-2.0

CREATE SCHEMA IF NOT EXISTS identity;
CREATE TABLE identity.users (
    id            TEXT PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    role          TEXT NOT NULL CHECK (role IN ('admin', 'user')),
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE SCHEMA IF NOT EXISTS quota;
CREATE TABLE quota.user_limits (
    user_id    TEXT PRIMARY KEY,
    cpu_milli  INTEGER NOT NULL CHECK (cpu_milli > 0),
    memory_mib INTEGER NOT NULL CHECK (memory_mib > 0),
    disk_gib   INTEGER NOT NULL CHECK (disk_gib > 0)
);

CREATE SCHEMA IF NOT EXISTS workspace;
CREATE TABLE workspace.workspaces (
    id             TEXT PRIMARY KEY,
    owner_id       TEXT NOT NULL,
    name           TEXT NOT NULL,
    image_id       TEXT NOT NULL,
    node_id        TEXT NOT NULL,
    cpu_milli      INTEGER NOT NULL,
    memory_mib     INTEGER NOT NULL,
    disk_gib       INTEGER NOT NULL,
    status         TEXT NOT NULL,
    status_message TEXT NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX workspaces_owner_idx ON workspace.workspaces (owner_id);
