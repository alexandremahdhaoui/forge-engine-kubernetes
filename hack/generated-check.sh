#!/bin/sh

# Copyright 2026 Alexandre Mahdhaoui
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

set -eu

work=$(mktemp -d)
trap 'rm -r "$work"' EXIT

git diff HEAD >"$work/before"
git status --porcelain >>"$work/before"

forge build >/dev/null

git diff HEAD >"$work/after"
git status --porcelain >>"$work/after"

if ! diff "$work/before" "$work/after" >&2; then
    echo "forge build changed the files above. Run forge build and commit the result." >&2
    exit 1
fi

echo "forge build changed no file"
