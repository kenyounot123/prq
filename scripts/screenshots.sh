#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

shot() {
	name=$1 scenario=$2 rows=$3 lines=$4 height=$5
	for mode in dark light; do
		if [ "$mode" = dark ]; then
			fill="#0e1016" edge="#2b2f3a"
		else
			fill="#fbfbfd" edge="#d5d8e0"
		fi
		go run ./internal/demo/preview "$scenario" 100 "$rows" "$mode" | sed -n "$lines" |
			freeze --language ansi --background "$fill" --padding 14 --height "$height" \
				--border.radius 8 --border.width 1 --border.color "$edge" \
				--output "docs/assets/$name-$mode.svg"
	done
}

shot dashboard focus-ready 20 '1,$p' 371
shot ready focus-ready 20 '3,6p' 102
shot blocked focus-blocked 20 '8,11p' 102
shot inspector inspector 22 '1,$p' 405
shot selection checked 20 '3,20p' 337
