package particles

import (
	"project-particles/config"
	"project-particles/particle"

	"github.com/hajimehoshi/ebiten/v2"
)

// Update met à jour l’état du système de particules.
// Elle gère :
// - le déplacement et la rotation,
// - les collisions avec les bords (rebonds) ou la gravité,
// - la disparition progressive (opacité / durée de vie),
// - l’apparition de nouvelles particules.
func (s *System) Update() {

	// Taille de référence d’une particule (utilisée pour les collisions)
	var particleSize float64 = 5

	// Parcours de toutes les particules actives du système
	for e := s.Content.Front(); e != nil; e = e.Next() {

		p := e.Value.(*particle.Particle)

		// Ignore les particules désactivées
		if !p.Active {
			continue
		}

		// ----- Gestion du mouvement -----
		if config.General.RebondMur {

			// Cas avec rebond sur les bords de la fenêtre
			// La vitesse est inversée lors d’un choc
			// et légèrement réduite pour éviter des oscillations infinies

			// Bord droit
			if p.PositionX > float64(config.General.WindowSizeX)-(2*p.ScaleX*config.General.Dx) {
				p.VitesseX = -p.VitesseX
				p.PositionX = float64(config.General.WindowSizeX) - (particleSize * p.ScaleX)

				if p.VitesseX < -3 {
					p.VitesseX += 0.5
				}
				if p.VitesseX > 3 {
					p.VitesseX -= 0.5
				}
			}

			// Bord gauche
			if p.PositionX < 1 {
				p.VitesseX = -p.VitesseX
				p.PositionX = 0

				if p.VitesseX < -3 {
					p.VitesseX += 0.5
				}
				if p.VitesseX > 3 {
					p.VitesseX -= 0.5
				}
			}

			// Bord bas
			if p.PositionY >= float64(config.General.WindowSizeY)-(2*p.ScaleY*config.General.Dy) {
				p.VitesseY = -p.VitesseY
				p.PositionY = float64(config.General.WindowSizeY) - (particleSize * p.ScaleY)

				if p.VitesseY < -3 {
					p.VitesseY += 0.5
				}
				if p.VitesseY > 3 {
					p.VitesseY -= 0.5
				}
			}

			// Bord haut
			if p.PositionY <= 0 {
				p.VitesseY = -p.VitesseY
				p.PositionY = 0

				if p.VitesseY < -3 {
					p.VitesseY += 0.5
				}
				if p.VitesseY > 3 {
					p.VitesseY -= 0.5
				}
			}

		} else {

			// Cas sans rebond : chute sous l’effet de la gravité
			p.VitesseY += 0.1 * config.General.Gravité

			// Ralentissement horizontal progressif
			if p.VitesseX < 0 {
				p.VitesseX += 0.2
			} else if p.VitesseX > 0 {
				p.VitesseX -= 0.2
			}

			// Suppression si la particule sort du cadre
			if p.EstDansCadre() == false {
				Delsysteme(p, s.RecycledParticles)
			}
		}

		// ----- Mise à jour de la position et de la rotation -----
		p.PositionY += p.VitesseY
		p.PositionX += p.VitesseX
		p.Rotation += p.VitesseRotation

		//Changement de couleur de toutes les particules si le mode global est activé
		if config.General.GlobalCouleur {
			p.ColorRed = config.General.Red
			p.ColorGreen = config.General.Green
			p.ColorBlue = config.General.Blue
		}

		// ----- Gestion de la durée de vie -----
		// L’opacité diminue progressivement jusqu’à disparition
		p.Lifetime++
		p.Opacity = 1 - float64(p.Lifetime)/float64(config.General.MaxLifetime)

		// Suppression lorsque la durée de vie maximale est atteinte
		if p.Lifetime >= config.General.MaxLifetime {
			Delsysteme(p, s.RecycledParticles)
		}
	}
	if config.General.Couleur {
		particle.Update_couleur()
	}
	// ----- Apparition de nouvelles particules -----
	// Le SpawnRate est additionné à chaque frame dans une variable accumulatrice.
	// Lorsqu’une valeur entière est atteinte, ce nombre de particules est créé.
	// La partie décimale restante est conservée pour les frames suivantes,
	// ce qui permet de gérer des taux d’apparition non entiers
	// (ex : 0,5 particule par frame = 1 particule toutes les 2 frames).
	config.General.SpawnNumber += config.General.SpawnRate
	i := int(config.General.SpawnNumber)
	config.General.SpawnNumber -= float64(i)

	mx, my := ebiten.CursorPosition()
	config.General.MouseX = float64(mx)
	config.General.MouseY = float64(my)

	// Ajout effectif des nouvelles particules
	for e := 0; e < i; e++ {
		s.Content.PushBack(particle.AddSysteme())
	}
}
