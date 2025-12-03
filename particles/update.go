package particles

import "project-particles/config"

// Update mets à jour l'état du système de particules (c'est-à-dire l'état de
// chacune des particules) à chaque pas de temps. Elle est appellée exactement
// 60 fois par seconde (de manière régulière) par la fonction principale du
// projet.
// C'est à vous de développer cette fonction.
func (s *System) Update() {
	for e := s.Content.Front(); e != nil; e = e.Next() {
		p := e.Value.(*Particle)
		if config.General.RebondMur {
			if p.PositionX >= float64(config.General.WindowSizeX)-(2*p.ScaleX) || p.PositionX < 1 {
				p.VitesseX = -p.VitesseX
				if p.VitesseX < 3 {
					p.VitesseX += 0.5
				}
				if p.VitesseX > 3 {
					p.VitesseX -= 0.5
				}
			}
			if p.PositionY >= float64(config.General.WindowSizeY)-(2*p.ScaleY) || p.PositionY <= 0 {
				print(p.VitesseY)
				p.VitesseY = -p.VitesseY
				if p.VitesseY < -3 {
					p.VitesseY += 0.5
				}
				if p.VitesseY > 3 {
					p.VitesseY -= 0.5
				}
			}
		} else {
			p.VitesseY += 0.1 * config.General.Gravité
			if p.VitesseX < 0 {
				p.VitesseX += 0.2
			} else if p.VitesseX > 0 {
				p.VitesseX -= 0.2
			}
		}

		p.PositionY += p.VitesseY
		p.PositionX += p.VitesseX

	}
	config.General.SpawnNumber += config.General.SpawnRate
	i := int(config.General.SpawnNumber)
	config.General.SpawnNumber -= float64(i)
	for e := 0; e < i; e++ {
		s.Content.PushBack(AddSysteme())
	}

}
