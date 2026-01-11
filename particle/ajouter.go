package particle

import (
	"math/rand"
	"project-particles/config"
)

// AddSysteme crée et initialise une nouvelle particule
// en fonction de la configuration globale (spawn aléatoire ou non,
// rebond sur les murs, gravité, taille de la fenêtre, etc.).
func AddSysteme() *Particle {

	// Cas 1 : apparition aléatoire des particules dans la fenêtre
	if config.General.RandomSpawn {

		// VX et VY représentent les vitesses initiales de la particule
		// Par défaut :
		// - pas de déplacement horizontal
		// - vitesse verticale égale à la gravité
		VX := 0.0
		VY := 1 * config.General.Gravité

		// Si le rebond sur les murs est activé,
		// la particule reçoit une vitesse initiale plus importante
		// afin de garantir des collisions visibles
		if config.General.RebondMur {

			// Vitesse verticale aléatoire, strictement >= 3
			VY = float64(rand.Intn(11)) + 3

			// Vitesse horizontale aléatoire, strictement >= 3
			VX = float64(rand.Intn(11)) + 3

			// Inversion aléatoire du signe de la vitesse horizontale
			// pour permettre un déplacement à gauche ou à droite
			if rand.Intn(2) == 1 {
				VX = -VX
			}

			// Deuxième tirage aléatoire pour diversifier les directions possibles
			if rand.Intn(2) == 1 {
				VX = -VX
			}
		}

		// Création et initialisation complète de la particule
		return &Particle{

			// Position initiale aléatoire dans les limites de la fenêtre
			PositionX: float64(rand.Intn(config.General.WindowSizeX-1)) + rand.Float64(),
			PositionY: float64(rand.Intn(config.General.WindowSizeY-2)) + rand.Float64(),

			// Vitesses courantes et vitesses initiales (utiles pour les resets ou calculs)
			VitesseX:         VX,
			VitesseInitialeX: VX,
			VitesseY:         VY,
			VitesseInitialeY: VY,

			// Facteurs d’échelle de la particule
			ScaleX: 1.05,
			ScaleY: 1.05,

			// Couleur initiale (blanc)
			ColorRed:   1,
			ColorGreen: 1,
			ColorBlue:  1,

			// Opacité maximale à la création
			Opacity: 1,

			// Vitesse de rotation constante
			VitesseRotation: 0.05,

			// Durée de vie initiale (0 à la création)
			Lifetime: 0,

			// Particule active dès son apparition
			Active: true,
		}

	} else {
		// Cas 2 : spawn non aléatoire (mode déterministe)

		// Vitesse horizontale aléatoire :
		// randInt(-15 .. 5) + randFloat() + 3
		// => intervalle approximatif [-12 .. 9]
		VX := float64(rand.Intn(5-(-15)+1)-15) + rand.Float64() + 3

		// Vitesse verticale :
		// -randInt(0 .. 9) + 3 => intervalle [-7 .. 3]
		VY := -float64(rand.Intn(10)) + 3

		return &Particle{

			// Position fixe au centre de la fenêtre
			PositionX: float64(config.General.WindowSizeX) / 2,
			PositionY: float64(config.General.WindowSizeY) / 2,

			// Vitesses et vitesses initiales
			VitesseX:         VX,
			VitesseInitialeX: VX,
			VitesseY:         VY,
			VitesseInitialeY: VY,

			// Échelle par défaut
			ScaleX: 1.05,
			ScaleY: 1.05,

			// Couleur blanche
			ColorRed:   1,
			ColorGreen: 1,
			ColorBlue:  1,

			// Opacité maximale
			Opacity: 1,

			// Rotation constante
			VitesseRotation: 0.05,

			// Particule nouvellement créée
			Lifetime: 0,
			Active:   true,
		}
	}
}
