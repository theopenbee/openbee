package chat

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"log"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	imageCopyFeedback = 1900 * time.Millisecond
	copyCommand       = "copy"
)

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

type imageCopy struct {
	busy   *ui.Signal[string]
	copied *ui.Signal[string]
	cancel *func()
}

func newImageCopy() imageCopy {
	return imageCopy{busy: ui.NewSignal(""), copied: ui.NewSignal(""), cancel: new(func())}
}

func (ic imageCopy) reset() {
	ic.busy.Set("")
	ic.copied.Set("")
	if *ic.cancel != nil {
		(*ic.cancel)()
		*ic.cancel = nil
	}
}

func (v *View) copyCommands(c *ui.Context, name string) func(ui.InputEvent) {
	return func(ev ui.InputEvent) {
		if ev.Kind == ui.InputCommand && ev.Text == copyCommand {
			v.copyImage(c, name)
		}
	}
}

func (v *View) copyAction(c *ui.Context, name string) viewerAction {
	copied := func() bool { return v.copying.copied.Get() == name }
	return viewerAction{
		text: func() string {
			if copied() {
				return locales.ArcCopyButtonCopied()
			}
			return locales.ArcCopyButtonCopy()
		},
		reserve: locales.ArcCopyButtonCopied(),
		label:   locales.ChatCopyImage(),
		icon: func() string {
			if copied() {
				return "check"
			}
			return "copy"
		},
		busy:  func() bool { return v.copying.busy.Get() == name },
		click: func() { v.copyImage(c, name) },
	}
}

func (v *View) copyImage(c *ui.Context, name string) {
	if v.copying.busy.Peek() != "" {
		return
	}
	v.copying.busy.Set(name)
	gen := v.mediaGen
	v.s.MediaFile(name, func(localPath string, err error) {
		if v.mediaGen != gen {
			return
		}
		if err != nil {
			v.copyDone(c, name, nil, err)
			return
		}
		go func() {
			data, err := clipboardPNG(localPath)
			v.s.Post(func() {
				if v.mediaGen == gen {
					v.copyDone(c, name, data, err)
				}
			})
		}()
	})
}

func (v *View) copyDone(c *ui.Context, name string, data []byte, err error) {
	v.copying.busy.Set("")
	if err != nil {
		log.Printf("chat: copy image %s: %v", name, err)
		v.s.Toast(kit.Toast{Tone: kit.ToneDanger, Title: locales.ChatCopyImageFailed()})
		return
	}
	c.Clipboard().SetData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, data))))
	v.copying.copied.Set(name)
	if cancel := *v.copying.cancel; cancel != nil {
		cancel()
	}
	*v.copying.cancel = c.After(imageCopyFeedback, func() {
		*v.copying.cancel = nil
		v.copying.copied.Set("")
	})
}

func clipboardPNG(path string) ([]byte, error) {
	data, err := readMediaFile(path)
	if err != nil {
		return nil, err
	}
	if bytes.HasPrefix(data, pngSignature) {
		return data, nil
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if int64(cfg.Width)*int64(cfg.Height) > maxPhotoPixels {
		return nil, fmt.Errorf("%w: %dx%d pixels", errImageTooLarge, cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if o := exifOrientation(data); o > 1 {
		img = orientPhoto(toRGBA(img), o)
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func toRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok && rgba.Rect.Min == (image.Point{}) {
		return rgba
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out
}
