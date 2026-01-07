package particles

import ("project-particles/config"
"project-particles/particle")



func (s *System) Update() {
	/* Permet de mettre a jour l'etat d'une particule, et d'en ajouter de nouvelle si necessaire. La fonction Update utilise les valeur de Config pour agire sur es particule */

	var particleSize float64 = 5
	for e := s.Content.Front(); e != nil; e = e.Next() {

		p := e.Value.(*particle.Particle)
		if !p.Active {
			continue
		}
		if config.General.RebondMur {
			// rebond sur les bordure de l'écran
			// vitesse reduite a chaque rebond avec une vitesse min de 3 pour reduir les bug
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
			// Chute
			p.VitesseY += 0.1 * config.General.Gravité
			if p.VitesseX < 0 {
				p.VitesseX += 0.2
			} else if p.VitesseX > 0 {
				p.VitesseX -= 0.2
			}
			//suprime si depasse de l'écran par le bas
			if p.EstDansCadre() == false {
				Delsysteme(p, s.RecycledParticles)
				
			}
		}

		// Déplacement et rotation
		p.PositionY += p.VitesseY
		p.PositionX += p.VitesseX
		p.Rotation += p.VitesseRotation

		// modifie l'opacité selon le temps pour faire disparaitre les particule au fur et a mesure du temps
		p.Lifetime = p.Lifetime + 1
		p.Opacity = 1 - float64(p.Lifetime)/float64(config.General.MaxLifetime)
		if p.Lifetime >= config.General.MaxLifetime {
			Delsysteme(p, s.RecycledParticles)
		}

	}
	// ajout de nouvelle partiule dans le systeme 
	config.General.SpawnNumber += config.General.SpawnRate
	i := int(config.General.SpawnNumber)
	config.General.SpawnNumber -= float64(i)
	for e := 0; e < i; e++ {
		s.Content.PushBack(particle.AddSysteme())

	}

}
