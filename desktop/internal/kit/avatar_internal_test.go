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
	for _, state := range []string{"idle", "working", "smile", "error"} {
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
	busy := ui.NewSignal(false)
	tt := ui.NewTesterWith(func() {
		theme.Install()
		LiveBeeAvatar(theme.Adaptive(), AvatarXL, busy.Get)
	}, 100, 100, ui.TesterOptions{ReduceMotion: true})
	before := string(tt.Image().Pix)
	busy.Set(true)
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
