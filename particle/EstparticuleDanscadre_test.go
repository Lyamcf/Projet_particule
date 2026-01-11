package particle

import (
	"project-particles/config"
	"testing"
)

// TestTrue vérifie que la méthode EstDansCadre()
// retourne true lorsque la particule est positionnée
// à l'intérieur des limites de la fenêtre.
func TestTrue(t *testing.T) {
	// Création d'une particule placée au centre de la fenêtre
	p := &Particle{
		PositionX: float64(config.General.WindowSizeX) / 2,
		PositionY: float64(config.General.WindowSizeY) / 2,

		VitesseX:         0,
		VitesseInitialeX: 0,
		VitesseY:         0,
		VitesseInitialeY: 0,

		ScaleX: 1.05,
		ScaleY: 1.05,

		ColorRed:   1,
		ColorGreen: 1,
		ColorBlue:  1,

		Opacity: 1,

		VitesseRotation: 0.05,

		Lifetime: 0,
	}

	// La particule étant dans le cadre, EstDansCadre()
	// doit retourner true
	if !p.EstDansCadre() {
		t.Fatal("Dans le cadre mais vous indiquez que non !")
	}
}

// TestFalse vérifie que la méthode EstDansCadre()
// retourne false lorsque la particule est en dehors
// des limites de la fenêtre.
func TestFalse(t *testing.T) {
	// Marge volontaire pour placer la particule hors du cadre
	marge := 15.0

	// Création d'une particule positionnée en dehors de la fenêtre
	p := &Particle{
		PositionX: float64(config.General.WindowSizeX) + marge,
		PositionY: float64(config.General.WindowSizeY) + marge,

		VitesseX:         0,
		VitesseInitialeX: 0,
		VitesseY:         0,
		VitesseInitialeY: 0,

		ScaleX: 1.05,
		ScaleY: 1.05,

		ColorRed:   1,
		ColorGreen: 1,
		ColorBlue:  1,

		Opacity: 1,

		VitesseRotation: 0.05,

		Lifetime: 0,
	}

	// La particule étant hors du cadre, EstDansCadre()
	// doit retourner false
	if p.EstDansCadre() {
		t.Fatal("Pas dans le cadre mais vous indiquez que si !")
	}
}
