package widget

import (
	"time"

	"github.com/amken3d/immygo/style"
)

// pendingTarget holds an animation target set outside layout (by Show,
// Open, Push and the like, which have no frame time). The next layout
// starts the animation at its frame time, gtx.Now, so animations run on
// the frame clock that tests can move.
type pendingTarget struct {
	v   float32
	set bool
}

// to records target v for the next layout.
func (p *pendingTarget) to(v float32) { p.v, p.set = v, true }

// start starts a recorded target on a at time now, once.
func (p *pendingTarget) start(now time.Time, a *style.FloatAnimator) {
	if p.set {
		a.SetTargetAt(now, p.v)
		p.set = false
	}
}
