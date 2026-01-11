package particles

import "project-particles/particle"

// Delsysteme supprime une particule du système actif
// et l’ajoute à la structure de recyclage.
//
// La particule est désactivée, 
// ses paramètres sont réinitialisés, 
// puis elle est empilée dans le recycleur
// afin d’être réutilisée ultérieurement.
func Delsysteme(p *particle.Particle, r *Recyclage) {

	// Désactivation de la particule :
	// elle ne sera plus mise à jour ni affichée
	p.Active = false

	// Déplacement hors de la zone visible afin d’éviter
	// tout affichage ou interaction résiduelle
	p.PositionX = -1000
	p.PositionY = -1000

	// Réinitialisation des vitesses de déplacement
	p.VitesseX = 0
	p.VitesseY = 0

	// Ajout de la particule dans la pile de recyclage
	// (comportement LIFO)
	r.ajout(p)
}
