package particle

import "project-particles/config"

func UpdateMouseFollow(p *Particle) {

	// Position initiale de la souris
	p.PositionX = config.General.MouseX
	p.PositionY = config.General.MouseY

}
