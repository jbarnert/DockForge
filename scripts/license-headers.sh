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

set -euo pipefail

MODE="${1:-check}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

TEXT='Copyright 2026 The DockForge Authors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.'

make_header() {
  local prefix="$1"
  while IFS= read -r line; do
    if [ -z "$line" ]; then echo "${prefix%% }"; else echo "${prefix}${line}"; fi
  done <<< "$TEXT"
  echo "${prefix%% }"
  echo "${prefix}SPDX-License-Identifier: Apache-2.0"

}

missing=0
while IFS= read -r f; do
  head -n 20 "$f" | grep -q "SPDX-License-Identifier: Apache-2.0" && continue
  if [ "$MODE" = "check" ]; then echo "missing header: $f"; missing=1; continue; fi

  case "$f" in
    *.go|*.ts|*.tsx|*.js|*.css) hdr="$(make_header '// ')"; [[ "$f" == *.css ]] && hdr="/*
$(make_header ' * ')
 */" ;;
    *.sql) hdr="$(make_header '-- ')" ;;
    *) hdr="$(make_header '# ')" ;;
  esac

  tmp="$(mktemp)"
  first="$(head -n1 "$f")"
  if [[ "$first" == '#!'* ]]; then
    { echo "$first"; echo "$hdr"; echo; tail -n +2 "$f"; } > "$tmp"
  else
    { echo "$hdr"; echo; cat "$f"; } > "$tmp"
  fi
  cat "$tmp" > "$f"; rm -f "$tmp"
  echo "added header: $f"
done < <(git ls-files -co --exclude-standard 2>/dev/null | grep -E '\.(go|ts|tsx|css|sh|py|yml|yaml|sql)$|(^|/)(Dockerfile|Makefile|Caddyfile)$' | grep -vE '(^|/)(node_modules|dist)/|package-lock' || true)

exit $missing
