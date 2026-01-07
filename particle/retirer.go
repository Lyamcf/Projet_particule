package particle
import "project-particles/config"


def Delsysteme(p *Particle)  {
	// Supprime une particule du système

	p.active = false
	p.PositionX = -1000
	p.PositionY = -1000
	p.VitesseX = 0
	p.VitesseY = 0
	
	config.r.ajoute(p)


}