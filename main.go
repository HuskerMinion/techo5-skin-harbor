// Command techo5-skin-harbor is a TECHO5 add-on that gives the Screen skin setting one more choice,
// "Harbor": deep slate water at dusk behind the screen, cards like wet stone with a brass edge, and
// pale words that read easily from across a room. It paints its picture once at start, hands the pack
// to the device (skin.file, skin.pack), and then only waits: the device wears the skin itself.
//
// It is also the example to copy for a skin of your own: change pack and water() to your design.
package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"math"
	"os"
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	path := os.Getenv(addonapi.EnvSocket)
	if path == "" {
		return fmt.Errorf("%s is not set: start it from the device, or from techo5-addon-fake", addonapi.EnvSocket)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c, err := addonapi.Dial(ctx, path)
	if err != nil {
		return err
	}
	defer c.Close()
	files, err := packFiles()
	if err != nil {
		return err
	}
	for name, b := range files {
		if _, err := c.PutSkinFile(ctx, name, b); err != nil {
			return fmt.Errorf("file %s: %w", name, err)
		}
	}
	warnings, err := c.SetSkinPack(ctx, []byte(pack))
	if err != nil {
		return fmt.Errorf("pack: %w", err)
	}
	for _, w := range warnings {
		log.Printf("the device set aside: %s", w)
	}
	cancel()
	log.Printf("Harbor is set")
	// Nothing more to do: the device draws the skin. Events are read so the connection stays healthy,
	// and when it closes the add-on exits and is started again, giving its pack again.
	for {
		select {
		case <-c.Events():
		case <-c.Done():
			return nil
		}
	}
}

// pack is the skin: the format is in TECHO5's add-on API reference (docs/addon-api.md, "Skins").
// Every word color reads at 4.5:1 or better on the ground, the cards and the water; the device
// refuses a pack that does not.
const pack = `{
  "skin": 1,
  "id": "harbor",
  "name": "Harbor",
  "colors": {
    "ground": "#0f1c26",
    "accent": "#e0b45c",
    "text": "#eef3f6",
    "dim": "#a9b8c4",
    "rules": "#2c4152",
    "card": "#18293a",
    "on": "#e0b45c"
  },
  "font": "inter",
  "card": { "radius": 18, "outline": 1, "fill": "gradient", "gradient": "#122230", "blur": 0.7 },
  "on": { "style": "outline" },
  "background": { "kind": "image", "image": "water.jpg" }
}`

// packFiles is every file the pack names, by name.
func packFiles() (map[string][]byte, error) {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, water(), &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return map[string][]byte{"water.jpg": b.Bytes()}, nil
}

// The water's size: the Show 8's screen; the device scales it to cover any screen.
const waterW, waterH = 1280, 800

// water paints dusk over still water: a sky a little lighter toward the horizon, then the water,
// darker toward the bottom, with long soft ripples and the faint brass of a light across it. It stays
// dark everywhere, so the pale words read on every part of it.
func water() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, waterW, waterH))
	sky, horizon, deep := rgbf(0x12, 0x22, 0x30), rgbf(0x1c, 0x30, 0x40), rgbf(0x0b, 0x16, 0x1f)
	brass := rgbf(0x6a, 0x58, 0x36)
	line := 0.42 * waterH
	for y := range waterH {
		fy := float64(y)
		for x := range waterW {
			fx := float64(x)
			var c [3]float64
			if fy < line {
				c = mix(sky, horizon, math.Pow(fy/line, 2))
			} else {
				k := (fy - line) / (waterH - line)
				c = mix(horizon, deep, math.Sqrt(k))
				// Ripples: long, low waves that flatten toward the far shore.
				r := math.Sin(fx/97+fy*fy/5200) * math.Sin(fy/9.5+fx/410)
				c = mix(c, horizon, 0.18*k*(0.5+0.5*r))
				// A light on the far shore laid across the water, broken by the ripples.
				d := math.Abs(fx-0.68*waterW) / (40 + 160*k)
				if glint := math.Exp(-d*d) * (0.5 + 0.5*r) * (1 - k); glint > 0.01 {
					c = mix(c, brass, 0.45*glint)
				}
			}
			img.SetRGBA(x, y, color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 0xff})
		}
	}
	return img
}

func rgbf(r, g, b uint8) [3]float64 { return [3]float64{float64(r), float64(g), float64(b)} }

func mix(a, b [3]float64, t float64) [3]float64 {
	t = math.Max(0, math.Min(1, t))
	return [3]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}
