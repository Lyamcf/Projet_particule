package particles

import (
	"container/list"
	"math/rand"
	"project-particles/config"
)

func NewSystem() System {
	// Création d'un nouveuax systeme en prenant en compte les differentte valeur de Config
	//2 manière d'apparition soit aléatoirement soit au centre en fontaine.

	l := list.New()
	for i := 0; i < config.General.InitNumParticles; i++ {
		// VX et VY correspond a la vitesse de la particule a la création
		// Permet d'avoir une vitesse positif ou négatifs a l'initialisation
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
				ScaleX:           1.05, ScaleY: 1.05,
				ColorRed: 1, ColorGreen: 1, ColorBlue: 1,
				Opacity:         1,
				VitesseRotation: 0.05,
				Lifetime:        0,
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
				ScaleX:           1.05, ScaleY: 1.05,
				ColorRed: 1, ColorGreen: 1, ColorBlue: 1,
				Opacity:         1,
				VitesseRotation: 0.05,
				Lifetime:        0,
			})
		}
	}
	return System{Content: l}
}
