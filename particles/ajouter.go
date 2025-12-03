package particles

import (
	"math/rand"
	"project-particles/config"
)

// NewSystem est une fonction qui initialise un système de particules et le
// retourne à la fonction principale du projet, qui se chargera de l'afficher.
// C'est à vous de développer cette fonction.
// Dans sa version actuelle, cette fonction affiche une particule blanche au
// centre de l'écran.
func AddSysteme() *Particle {
	if config.General.RandomSpawn {
		return &Particle{
			PositionX: float64(rand.Intn(config.General.WindowSizeX-1)) + rand.Float64(),
			PositionY: float64(rand.Intn(config.General.WindowSizeY-2)) + rand.Float64(),
			VitesseX:  0,
			VitesseY:  1 * config.General.Gravité,
			ScaleX:    1, ScaleY: 1,
			ColorRed: 0, ColorGreen: 1, ColorBlue: 1,
			Opacity: 1,
		}
	} else {
		return &Particle{
			PositionX: float64(config.General.WindowSizeX) / 2,
			PositionY: float64(config.General.WindowSizeY) / 2,
			VitesseX:  float64(rand.Intn(15-(-15)+1)-15) + rand.Float64(),
			VitesseY:  -float64(rand.Intn(20)),
			ScaleX:    1, ScaleY: 1,
			ColorRed: 0, ColorGreen: 1, ColorBlue: 1,
			Opacity: 1,
		}
	}

}
