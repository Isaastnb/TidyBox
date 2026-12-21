#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd -- "$script_dir/.." && pwd)"
install_dir="${TIDYBOX_INSTALL_DIR:-"$HOME/.local/bin"}"

if ! command -v go >/dev/null 2>&1; then
	echo "Go is required to install TidyBox." >&2
	exit 1
fi

mkdir -p "$install_dir"
temp_dir="$(mktemp -d)"

cleanup() {
	rm -f -- "$temp_dir/tidybox"
	rmdir -- "$temp_dir"
}
trap cleanup EXIT

(
	cd "$repo_root"
	go build -o "$temp_dir/tidybox" ./cmd/tidybox
)
install -m 0755 "$temp_dir/tidybox" "$install_dir/tidybox"

printf 'Installed TidyBox to %s/tidybox\n' "$install_dir"
case ":${PATH}:" in
	*":${install_dir}:"*)
		printf 'Run: tidybox --help\n'
		;;
	*)
		printf 'Add %s to your PATH to run "tidybox" from any directory.\n' "$install_dir"
		;;
esac
