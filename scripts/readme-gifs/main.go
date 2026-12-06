// Command readme-gifs records the animated GIFs in the README by running
// ImmyGo views offscreen, replaying scripted mouse and keyboard input, and
// encoding the frames with ffmpeg. Nothing is shown on screen and the
// scripts are fixed, so the GIFs can be regenerated whenever the UI
// changes:
//
//	go run ./scripts/readme-gifs                 # all GIFs into assets/
//	go run ./scripts/readme-gifs -scene hero     # one GIF
//	go run ./scripts/readme-gifs -scene hero -keyframes 5 -keydir /tmp/kf
//
// -keyframes N also writes every Nth frame, and the last one, as PNGs,
// which helps when adjusting a script's coordinates. Needs ffmpeg on PATH
// and a GPU that Gio's headless renderer can use (EGL on Linux).
//
// Frames are drawn in real time, because widget animations run on the
// wall clock; a machine that cannot draw a frame within the frame interval
// makes those animations look faster in the GIF. Scripts aim at fixed
// positions in dp, so a layout change in a recorded view can mean
// adjusting the coordinates in the scene's script.
//
// Each scene runs in its own process, so state (scroll positions, cached
// buttons, open popups) cannot leak from one GIF into the next.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

// scene is one GIF: its size and timing, and a setup function returning
// the view to record and the script that drives it.
type scene struct {
	cfg   sceneConfig
	setup func() (build func() ui.View, th func() *theme.Theme, script func(r *recorder))
}

var scenes = []scene{
	{sceneConfig{name: "hero", size: pt(960, 600), scale: 1.5, fps: 25, outWidth: 900}, heroScene},
	{sceneConfig{name: "live-data", size: pt(960, 540), scale: 1.5, fps: 20, outWidth: 640, colors: 128}, liveDataScene},
	{sceneConfig{name: "node-canvas", size: pt(1030, 440), scale: 1.5, fps: 25, outWidth: 720}, nodeCanvasScene},
	{sceneConfig{name: "themes", size: pt(960, 600), scale: 1.5, fps: 20, outWidth: 720}, themesScene},
}

func main() {
	// Gio's headless renderer keeps a GL context current on this thread.
	runtime.LockOSThread()

	out := flag.String("out", "assets", "directory to write the GIFs to")
	name := flag.String("scene", "all", "scene to record, or all")
	keyframes := flag.Int("keyframes", 0, "also write every Nth frame as a PNG")
	keyDir := flag.String("keydir", os.TempDir(), "directory for -keyframes PNGs")
	flag.Parse()

	if *name == "all" {
		for _, s := range scenes {
			args := []string{"-out", *out, "-scene", s.cfg.name,
				"-keyframes", strconv.Itoa(*keyframes), "-keydir", *keyDir}
			cmd := exec.Command(os.Args[0], args...)
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			if err := cmd.Run(); err != nil {
				fail(fmt.Errorf("scene %s: %w", s.cfg.name, err))
			}
		}
		return
	}

	i := slices.IndexFunc(scenes, func(s scene) bool { return s.cfg.name == *name })
	if i < 0 {
		fail(fmt.Errorf("unknown scene %q", *name))
	}
	s := scenes[i]
	build, th, script := s.setup()
	r, err := newRecorder(s.cfg, *out, build, th)
	if err != nil {
		fail(err)
	}
	r.keyframes, r.keyDir = *keyframes, *keyDir
	if err := r.startEncoder(); err != nil {
		fail(err)
	}
	script(r)
	if err := r.finish(); err != nil {
		fail(err)
	}
}
