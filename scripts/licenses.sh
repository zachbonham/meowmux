#!/bin/sh
# Prints the licenses of Go and of every library built into meowmux, which
# ask to be included with copies of the program. Release builds include the
# result as THIRD_PARTY_LICENSES.txt. Fails if a library has no license file.
set -eu
cd "$(dirname "$0")/.."

# section prints a heading, then the license files in a directory.
section() {
	printf '\n%s\n%s\n' "================================================================================" "$1"
	found=
	for f in "$2"/LICEN[SC]E* "$2"/COPYING* "$2"/NOTICE* "$2"/PATENTS*; do
		[ -f "$f" ] || continue
		case $f in
		*/NOTICE* | */PATENTS*) ;;
		*) found=1 ;;
		esac
		printf '\n'
		cat "$f"
	done
	if [ -z "$found" ]; then
		echo "$1 has no license file in $2" >&2
		exit 1
	fi
}

go mod download
# The systems in .goreleaser.yaml, as each can need different libraries.
modules=$(for os in linux windows; do
	for arch in amd64 arm64; do
		CGO_ENABLED=0 GOOS=$os GOARCH=$arch go list -deps \
			-f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{"\t"}}{{.Dir}}{{end}}{{end}}' ./cmd/meowmux
	done
done | LC_ALL=C sort -u)

echo "meowmux is under the MIT license; see LICENSE. It includes the software below."

# Some Linux packages of Go leave its license out. The Go project's own
# libraries have the same one.
go=$(go env GOROOT)
[ -f "$go/LICENSE" ] || go=$(go list -m -f '{{.Dir}}' golang.org/x/sys)
section "The Go standard library and runtime" "$go"

tab=$(printf '\t')
while IFS=$tab read -r name dir; do
	section "$name" "$dir"
done <<END
$modules
END
