package particles

import (
	"container/list"
	"math/rand"
	"project-particles/config"
)

// NewSystem est une fonction qui initialise un système de particules et le
// retourne à la fonction principale du projet, qui se chargera de l'afficher.
// C'est à vous de développer cette fonction.
// Dans sa version actuelle, cette fonction affiche une particule blanche au
// centre de l'écran.
func NewSystem() System {
	l := list.New()
	for i := 0; i < config.General.InitNumParticles; i++ {
		if config.General.RandomSpawn {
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
			l.PushFront(&Particle{
				PositionX: float64(rand.Intn(config.General.WindowSizeX-1)) + rand.Float64(),
				PositionY: float64(rand.Intn(config.General.WindowSizeY-2)) + rand.Float64(),

				VitesseX:         VX,
				VitesseInitialeX: VX,
				VitesseY:         VY,
				VitesseInitialeY: VY,
				ScaleX:           0.05, ScaleY: 0.05,
				ColorRed: 50, ColorGreen: 100, ColorBlue: 10,
				Opacity:         1,
				VitesseRotation: 0.05,
			})
		} else {
			VX := float64(rand.Intn(5-(-15)+1)-15) + rand.Float64() + 3
			VY := -float64(rand.Intn(10)) + 3
			l.PushFront(&Particle{
				PositionX:        float64(config.General.WindowSizeX) / 2,
				PositionY:        float64(config.General.WindowSizeY) / 2,
				VitesseX:         VX,
				VitesseInitialeX: VX,
				VitesseY:         VY,
				VitesseInitialeY: VY,
				ScaleX:           0.05, ScaleY: 0.05,
				ColorRed: 15, ColorGreen: 15, ColorBlue: 15,
				Opacity:         1,
				VitesseRotation: 0.05,
			})
		}
	}
	return System{Content: l}
}
