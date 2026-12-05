package widget

import (
	"testing"
	"time"

	"gioui.org/op/clip"
)

// fakeClock is a frame clock for clipCache tests.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func countingCache(clock *fakeClock, builds *int) *clipCache[int] {
	return &clipCache[int]{
		build: func(int) clip.Op { *builds++; return clip.Op{} },
		now:   clock.now,
	}
}

// A screen that draws more distinct shapes per frame than one generation
// holds must not rebuild them every frame.
func TestClipCacheGrowsForLargeFrames(t *testing.T) {
	clock := &fakeClock{t: time.Now()}
	builds := 0
	c := countingCache(clock, &builds)
	const perFrame = 3000
	for frame := 0; frame < 5; frame++ {
		builds = 0
		for k := 0; k < perFrame; k++ {
			c.get(k)
		}
		clock.t = clock.t.Add(16 * time.Millisecond)
		if frame >= 2 && builds != 0 {
			t.Fatalf("frame %d rebuilt %d of %d shapes", frame, builds, perFrame)
		}
	}
	if c.limit > clipCacheMaxGeneration {
		t.Fatalf("generation grew to %d, past the cap %d", c.limit, clipCacheMaxGeneration)
	}
}

// Keys that change every frame (an animated resize) turn generations over
// every few frames and must not make the cache grow.
func TestClipCacheBoundedUnderChurn(t *testing.T) {
	clock := &fakeClock{t: time.Now()}
	builds := 0
	c := countingCache(clock, &builds)
	key := 0
	for frame := 0; frame < 2000; frame++ {
		for i := 0; i < 50; i++ {
			c.get(key)
			key++
		}
		clock.t = clock.t.Add(16 * time.Millisecond)
	}
	if c.limit != clipCacheGeneration {
		t.Fatalf("generation grew to %d under churn", c.limit)
	}
	if n := len(c.cur) + len(c.old); n > 2*clipCacheGeneration {
		t.Fatalf("cache holds %d entries, want at most %d", n, 2*clipCacheGeneration)
	}
}

func TestQuantizeStroke(t *testing.T) {
	seen := map[float32]bool{}
	for i := 0; i <= 100; i++ { // a 1px -> 2px focus animation
		seen[quantizeStroke(1+float32(i)/100)] = true
	}
	if len(seen) > 5 {
		t.Fatalf("animated stroke produced %d cache keys, want at most 5", len(seen))
	}
	if quantizeStroke(1.5) != 1.5 || quantizeStroke(1) != 1 {
		t.Fatal("common widths must be kept exactly")
	}
}
