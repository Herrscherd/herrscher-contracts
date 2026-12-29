#!/usr/bin/env bash
set -euo pipefail

owner=Herrscherd
module=github.com/Herrscherd/herrscher-contracts
contracts=$(cd "$(dirname "$0")/.." && pwd)
checkouts=$(mktemp -d)
trap 'rm -rf "$checkouts"' EXIT

repositories=$(gh repo list "$owner" --visibility public --no-archived --source --limit 200 --json name --jq '.[].name')
{ grep -vx "${module##*/}" <<<"$repositories" || true; } |
	xargs -P 8 -I '{}' git clone --quiet --depth 1 "https://github.com/$owner/{}" "$checkouts/{}"
importers=()
for checkout in "$checkouts"/*; do
	if [ -f "$checkout/go.mod" ] && grep -q "$module v" "$checkout/go.mod"; then
		importers+=("$checkout")
	fi
done
if [ "${#importers[@]}" -eq 0 ]; then
	echo "no importer of $module found under $owner" >&2
	exit 1
fi
echo "${#importers[@]} importers checked"

cd "$contracts"
go run ./tools/importerlag "$contracts" "${importers[@]}"
