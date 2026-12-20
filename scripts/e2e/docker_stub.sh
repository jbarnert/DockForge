#!/usr/bin/env bash
# Copyright 2026 The DockForge Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
#
# SPDX-License-Identifier: Apache-2.0

set -u
S="${STUB_STATE:?STUB_STATE is required}"
last="${*: -1}"
case "$1" in
  network)
    if [ "$2" = inspect ]; then
      [ -f "$S/net_$3" ] && exit 0
      echo "Error: No such network" >&2
      exit 1
    fi
    touch "$S/net_$last"
    ;;
  create)
    name=""
    prev=""
    for a in "$@"; do
      case "$a" in df-*) name="$a" ;; esac
      if [ "$prev" = "--label" ]; then
        case "$a" in
          dockforge.remote_port=*) echo "${a#*=}" > "$S/port_$name" ;;
          dockforge.owner=*) echo "${a#*=}" > "$S/owner_$name" ;;
        esac
      fi
      prev="$a"
    done
    echo stopped > "$S/st_$name"
    ;;
  start) echo running > "$S/st_$2" ;;
  stop) echo exited > "$S/st_$last" ;;
  rm) rm -f "$S/st_$last" "$S/port_$last" "$S/owner_$last" ;;
  ps)
    for f in "$S"/st_*; do
      [ -e "$f" ] || continue
      n="${f##*/st_}"
      echo "${n#df-}|$(cat "$f")|$(cat "$S/owner_$n" 2>/dev/null)"
    done
    ;;
  inspect)
    [ -f "$S/st_$last" ] || { echo "Error: No such object" >&2; exit 1; }
    echo "$(cat "$S/st_$last")|127.0.0.1|$(cat "$S/port_$last")"
    ;;
esac
exit 0
