package particles
import "project-particles/particle"



func Delsysteme(p *particle.Particle)  {
	// Supprime une particule du système

	p.active = false
	p.PositionX = -1000
	p.PositionY = -1000
	p.VitesseX = 0
	p.VitesseY = 0
	
	r.ajoute(p)


}