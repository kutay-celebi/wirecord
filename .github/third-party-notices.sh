#!/usr/bin/env bash
# Prints the licenses of everything that is inside wirecord.exe: the Go
# modules, Go itself and the fonts. Run it with `mise run notices`.
set -euo pipefail
export LC_ALL=C GOOS=windows GOARCH=amd64

section() {
	printf '\n%s\n%s\n%s\n\n' "$(printf '=%.0s' {1..80})" "$1" "$(printf '=%.0s' {1..80})"
	tr -d '\r' <"$2"
}

# A package can have a license of its own, so look in every folder from the
# package up to its module.
licenses() {
	local packages module root folder
	packages=$(go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Dir}}|{{$.Dir}}{{end}}{{end}}' ./cmd/wirecord)
	while IFS='|' read -r module root folder; do
		if ! find "$root" -maxdepth 1 -type f -iname 'licen[sc]e*' | grep -q .; then
			echo "$module has no license file" >&2
			return 1
		fi
		while :; do
			find "$folder" -maxdepth 1 -type f \( -iname 'licen[sc]e*' -o -iname 'copying*' -o -iname 'notice*' \) \
				-printf "$module|%p|$root\n"
			[ "$folder" = "$root" ] && break
			folder=$(dirname "$folder")
		done
	done <<<"$packages" | sort -u
}

echo "wirecord.exe contains the following third-party software and fonts."
echo "wirecord itself is under the MIT license, see the LICENSE file."

found=$(licenses)
while IFS='|' read -r module file root; do
	section "$module (${file#"$root"/})" "$file"
done <<<"$found"

section "Go (LICENSE)" "$(go env GOROOT)/LICENSE"
section "Rubik font" internal/tray/fonts/Rubik-OFL.txt
section "Tilt Warp font" internal/tray/fonts/TiltWarp-OFL.txt
