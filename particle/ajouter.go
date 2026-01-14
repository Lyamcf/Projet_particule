package particle

import (
	"math/rand"
	"project-particles/config"
)

// AddSysteme crée et initialise une nouvelle particule
// en fonction de la configuration globale
func AddSysteme() *Particle {

	p := &Particle{
		// Paramètres visuels communs
		ScaleX: 1.05,
		ScaleY: 1.05,

		ColorRed:   1,
		ColorGreen: 1,
		ColorBlue:  1,

		Opacity: 1,

		VitesseRotation: 0.05,
		Lifetime:        0,
		Active:          true,
	}

	// =========================
	// Couleur
	// =========================

	if config.General.Couleur {
		p.ColorRed = config.General.Red
		p.ColorGreen = config.General.Green
		p.ColorBlue = config.General.Blue
	}

	// =========================
	// CAS 1 : Spawn aléatoire
	// =========================

	if config.General.RandomSpawn {

		// -------- Générateur par défaut (fenêtre) --------

		VX := 0.0
		VY := 1 * config.General.Gravité

		if config.General.RebondMur {

			VY = float64(rand.Intn(11)) + 3
			VX = float64(rand.Intn(11)) + 3

			if rand.Intn(2) == 1 {
				VX = -VX
			}
			if rand.Intn(2) == 1 {
				VX = -VX
			}
		}

		p.PositionX = float64(rand.Intn(config.General.WindowSizeX-1)) + rand.Float64()
		p.PositionY = float64(rand.Intn(config.General.WindowSizeY-2)) + rand.Float64()

		p.VitesseX = VX
		p.VitesseInitialeX = VX
		p.VitesseY = VY
		p.VitesseInitialeY = VY

		return p
	}

	// =========================
	// CAS 2 : Spawn déterministe
	// =========================

	VX := float64(rand.Intn(5-(-15)+1)-15) + rand.Float64() + 3
	VY := -float64(rand.Intn(10)) + 3

	p.PositionX = float64(config.General.WindowSizeX) / 2
	p.PositionY = float64(config.General.WindowSizeY) / 2

	p.VitesseX = VX
	p.VitesseInitialeX = VX
	p.VitesseY = VY
	p.VitesseInitialeY = VY

	if config.General.FollowMouse && config.General.Suivi {

		UpdateMouseFollow(p)
	}

	// Générateur circulaire avec vitesse radiale
	if config.General.GeneratorType == "circle" {
		GenerateCircleRadial(p)
		return p
	}

	// -------- Générateur rectangle --------
	if config.General.GeneratorType == "rectangle" {
		GenerateRectangleContourRadial(p)
		return p
	}

	return p
}
