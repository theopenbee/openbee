package kit

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

func TestAvatarExpressions(t *testing.T) {
	if faces.head == nil || len(faces.antennae) == 0 {
		t.Fatal("missing Bee head or antennae")
	}
	for _, state := range []string{"idle", "working", "smile", "error", "thinking", "queued"} {
		if faces.eyes[state] == nil {
			t.Fatalf("missing eyes for %s", state)
		}
	}
}

func TestWorkersNeverWearBeeAntennae(t *testing.T) {
	seen := map[int]bool{}
	for i := range 200 {
		variant := workerAntennae(model.AvatarHash(fmt.Sprintf("worker-%d", i)))
		if variant < 1 || variant >= len(faces.antennae) {
			t.Fatalf("worker-%d wears antennae %d, want 1..%d", i, variant, len(faces.antennae)-1)
		}
		seen[variant] = true
	}
	if len(seen) != len(faces.antennae)-1 {
		t.Errorf("workers use %d antennae shapes, want %d", len(seen), len(faces.antennae)-1)
	}
}

func TestBeeAvatarReactsToActivity(t *testing.T) {
	status := ui.NewSignal(StatusIdle)
	tt := ui.NewTesterWith(func() {
		theme.Install()
		LiveBeeAvatar(theme.Adaptive(), AvatarXL, status.Get)
	}, 100, 100, ui.TesterOptions{ReduceMotion: true})
	before := string(tt.Image().Pix)
	status.Set(StatusThinking)
	tt.Frame()
	working := string(tt.Image().Pix)
	if working == before {
		t.Fatal("working Bee is indistinguishable with reduced motion")
	}
	tt.Advance(350 * time.Millisecond)
	if string(tt.Image().Pix) != working {
		t.Error("Bee moved while reduced motion was enabled")
	}
	tt.SetReduceMotion(false)
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	if string(tt.Image().Pix) == working {
		t.Error("working Bee did not move")
	}
}

func TestWorkerSmilesBrieflyOnReturnToIdle(t *testing.T) {
	status := ui.NewSignal("idle")
	tt := ui.NewTester(func() {
		theme.Install()
		WorkerAvatar(theme.Adaptive(), func() AvatarData {
			return AvatarData{ID: "w12", Status: status.Get()}
		}, AvatarMD, true)
	}, 50, 50)
	idle := string(tt.Image().Pix)
	status.Set("working")
	tt.Frame()
	working := string(tt.Image().Pix)
	status.Set("idle")
	tt.Frame()
	tt.Advance(650 * time.Millisecond)
	if smile := string(tt.Image().Pix); smile == idle || smile == working {
		t.Error("missing smile after working")
	}
	tt.Advance(350 * time.Millisecond)
	if string(tt.Image().Pix) != idle {
		t.Error("face did not return to idle")
	}
}

func TestPluginLogoFillsMostOfTheAvatar(t *testing.T) {
	for _, size := range []AvatarSize{AvatarSM, AvatarMD, AvatarLG, AvatarXL} {
		if share := size.logo() / size.diameter(); share < 0.55 || share > 0.6 {
			t.Errorf("size %v draws the logo at %v of the diameter, want 55-60%%", size, share)
		}
	}
}

func TestEveryStatusHasItsOwnFace(t *testing.T) {
	status := ui.NewSignal(StatusIdle)
	tt := ui.NewTesterWith(func() {
		theme.Install()
		WorkerAvatar(theme.Adaptive(), func() AvatarData {
			return AvatarData{ID: "w12", Status: status.Get()}
		}, AvatarXL, true)
	}, 100, 100, ui.TesterOptions{ReduceMotion: true})
	seen := map[string]string{}
	for _, st := range []string{StatusIdle, StatusWorking, StatusThinking, StatusQueued, StatusError} {
		status.Set(st)
		tt.Frame()
		pix := string(tt.Image().Pix)
		for other, was := range seen {
			if was == pix {
				t.Errorf("%s looks the same as %s with reduced motion", st, other)
			}
		}
		seen[st] = pix
	}
}

func TestThinkingAndWaitingFacesMove(t *testing.T) {
	for _, st := range []string{StatusThinking, StatusQueued} {
		tt := ui.NewTester(func() {
			theme.Install()
			WorkerAvatar(theme.Adaptive(), func() AvatarData {
				return AvatarData{ID: "w12", Status: st}
			}, AvatarXL, true)
		}, 100, 100)
		still := string(tt.Image().Pix)
		tt.Advance(600 * time.Millisecond)
		if string(tt.Image().Pix) == still {
			t.Errorf("%s face did not move", st)
		}
	}
}

func TestNeedsYouNudgesAgain(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Install()
		WorkerAvatar(theme.Adaptive(), func() AvatarData {
			return AvatarData{ID: "w12", Status: StatusError}
		}, AvatarXL, true)
	}, 100, 100)
	settle := nudgeSpan + 600*time.Millisecond
	tt.Advance(settle)
	rest := string(tt.Image().Pix)
	tt.Advance(nudgePeriod - settle + nudgeSpan/8)
	if string(tt.Image().Pix) == rest {
		t.Error("blocked face did not nudge again")
	}
}
