package particles

import (
	"project-particles/config"

	"testing"
)

func TestTrue(t *testing.T) {
	p := &Particle{
		PositionX:        float64(config.General.WindowSizeX) / 2,
		PositionY:        float64(config.General.WindowSizeY) / 2,
		VitesseX:         0,
		VitesseInitialeX: 0,
		VitesseY:         0,
		VitesseInitialeY: 0,
		ScaleX:           1.05, ScaleY: 1.05,
		ColorRed: 1, ColorGreen: 1, ColorBlue: 1,
		Opacity:         1,
		VitesseRotation: 0.05,
		Lifetime:        0,
	}
	if !p.EstDansCadre() {
		t.Fatal(" Dans le cadre mais vous induiquez que non!")
	}

}
func TestFalse(t *testing.T) {
	marge := 15.0
	p := &Particle{
		PositionX:        float64(config.General.WindowSizeX) + marge,
		PositionY:        float64(config.General.WindowSizeY) + marge,
		VitesseX:         0,
		VitesseInitialeX: 0,
		VitesseY:         0,
		VitesseInitialeY: 0,
		ScaleX:           1.05, ScaleY: 1.05,
		ColorRed: 1, ColorGreen: 1, ColorBlue: 1,
		Opacity:         1,
		VitesseRotation: 0.05,
		Lifetime:        0,
	}
	if p.EstDansCadre() {
		t.Fatal("pas Dans le cadre mais vous induiquez que si!")
	}

}
