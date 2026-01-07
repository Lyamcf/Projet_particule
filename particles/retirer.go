package particles
import "project-particles/particle"



func Delsysteme(p *particle.Particle, r *Recyclage)  {
	// Supprime une particule du système et l'ajoute à la liste des particules recyclables

	p.Active = false
	p.PositionX = -1000
	p.PositionY = -1000
	p.VitesseX = 0
	p.VitesseY = 0
	
	r.ajout(p)
	


}