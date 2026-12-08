#!/usr/bin/env bash
# Records the benchmark apps walking their four scenes, one at a time, and
# writes, for each one, OUTDIR/uibench-<fw>.mp4 with a PNG poster; with
# ImmyGo and GPUI both recorded, also the labelled side-by-side
# OUTDIR/uibench-side-by-side.{mp4,png,gif} for the README:
#
#   ./record.sh OUTDIR
#   FRAMEWORKS="immygo slint" ./record.sh OUTDIR   # a subset
#
# Videos are shown at 30 fps to keep the files small (the apps run at 60):
# ImmyGo's 1280 px wide, the others' 720 px. The GIF shows 3 s of each
# scene at real speed, 10 fps, 800 px wide. Each app is recorded on its
# own, one after the other, so none slows another down. All run the same
# scripted scenes for SECS seconds each, so the recordings stay in step.
# Needs an X11 session (the windows open on the current display for about
# 30 seconds each), ffmpeg, xwininfo, xprop, and bin/ from ./run.sh. FONT
# is a TTF for the side-by-side labels.
set -euo pipefail
cd "$(dirname "$0")"

out=${1:?usage: record.sh OUTDIR}
secs=${SECS:-6}
font=${FONT:-$HOME/.local/share/fonts/JetBrainsMono-Bold.ttf}
dur=$((4 * secs + 1))
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT
mkdir -p "$out"

# window_of PID CLASS TITLE: the id of the app's mapped X11 window. GPUI
# sets _NET_WM_PID but no class; Gio sets the class (the binary's name) but
# no pid; go-gui and Shirei set neither, only the title; the others set one
# or both. Only windows at least 600 px wide are checked, to keep this quick.
FRAMEWORKS="${FRAMEWORKS:-immygo gio fyne gogui shirei gpui slint tauri electron}"

window_of() {
	local pid=$1 class=$2 title=$3 id
	for _ in $(seq 100); do
		for id in $(xwininfo -root -tree | awk '/0x[0-9a-f]+/ { if (match($0, /[0-9]+x[0-9]+\+/)) { split(substr($0, RSTART, RLENGTH), s, "x"); if (s[1] + 0 >= 600) print $1 } }'); do
			props=$(xprop -id "$id" _NET_WM_PID WM_CLASS _NET_WM_NAME WM_NAME 2>/dev/null)
			if { grep -q "_NET_WM_PID(CARDINAL) = $pid\$" <<<"$props" || grep -q "\"$class\"" <<<"$props" ||
				grep -qF "= \"$title\"" <<<"$props"; } &&
				! grep -q mutter <<<"$props" &&
				xwininfo -id "$id" | grep -q 'Map State: IsViewable'; then
				echo "$id"
				return
			fi
		done
		sleep 0.1
	done
	echo "no window for pid $pid" >&2
	return 1
}

for fw in $FRAMEWORKS; do
	BENCH_SECS=$secs BENCH_WARMUP=1 BENCH_OUT="$tmp/$fw.json" "bin/uibench-$fw" >/dev/null 2>&1 &
	pid=$!
	case $fw in gogui) title="uibench — go-gui" ;; shirei) title="uibench — Shirei" ;; *) title="" ;; esac
	id=$(window_of "$pid" "uibench-$fw" "${title:-no title match}")
	ffmpeg -hide_banner -loglevel error -y -f x11grab -draw_mouse 0 -framerate 60 \
		-window_id "$id" -t "$dur" -i "$DISPLAY" -c:v libx264 -preset ultrafast -qp 0 "$tmp/$fw.mkv"
	wait "$pid" || true
	width=720
	[[ $fw == immygo ]] && width=1280
	ffmpeg -hide_banner -loglevel error -y -i "$tmp/$fw.mkv" -vf "fps=30,scale=$width:-2,format=yuv420p" \
		-c:v libx264 -crf 32 -preset slow -movflags +faststart -an "$out/uibench-$fw.mp4"
	# The poster is 5 s in, once the dashboard's traces fill most of the charts.
	ffmpeg -hide_banner -loglevel error -y -ss 5 -i "$out/uibench-$fw.mp4" -frames:v 1 "$out/uibench-$fw.png"
done

if [[ ! -f $tmp/immygo.mkv || ! -f $tmp/gpui.mkv ]]; then
	ls -l "$out"/uibench-*
	exit
fi
label="fontfile=$font:fontsize=22:fontcolor=white:box=1:boxcolor=0x101018@0.85:boxborderw=9:x=14:y=h-th-18"
graph="[0:v]fps=30,scale=720:-2,drawtext=$label:text='ImmyGo (Go)'[a];[1:v]fps=30,scale=720:-2,drawtext=$label:text='GPUI (Rust)'[b];[a][b]hstack=inputs=2,format=yuv420p[v]"
ffmpeg -hide_banner -loglevel error -y -i "$tmp/immygo.mkv" -i "$tmp/gpui.mkv" -filter_complex "$graph" -map '[v]' \
	-c:v libx264 -crf 32 -preset slow -movflags +faststart -an "$out/uibench-side-by-side.mp4"
ffmpeg -hide_banner -loglevel error -y -ss 1.5 -i "$out/uibench-side-by-side.mp4" -frames:v 1 "$out/uibench-side-by-side.png"
cuts='' ins=''
for i in 0 1 2 3; do
	cuts+="[0:v]trim=$((i * secs + 1)):$((i * secs + 4)),setpts=PTS-STARTPTS[s$i];"
	ins+="[s$i]"
done
ffmpeg -hide_banner -loglevel error -y -i "$out/uibench-side-by-side.mp4" -filter_complex \
	"${cuts}${ins}concat=n=4,fps=10,scale=800:-2:flags=lanczos,split[a][b];[a]palettegen=max_colors=96:stats_mode=diff[p];[b][p]paletteuse=dither=bayer:bayer_scale=5:diff_mode=rectangle" \
	"$out/uibench-side-by-side.gif"
ls -l "$out"/uibench-*
