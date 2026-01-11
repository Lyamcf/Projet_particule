package particle

import (
	"project-particles/config"
)

// EstDansCadre détermine si une particule se trouve encore
// dans les limites visibles de la fenêtre.
//
// Une marge de sécurité est appliquée afin d'éviter
// la suppression immédiate des particules proches du bord.
func (p *Particle) EstDansCadre() bool {

	// Marge de sécurité supplémentaire (en pixels)
	// permettant à la particule de dépasser légèrement
	// l'écran avant d'être considérée hors cadre
	marge := 10.0

	// Vérification des limites verticales et horizontales :
	// - en bas : PositionY > hauteur de la fenêtre + taille + marge
	// - en haut : PositionY < 0 - taille - marge
	// - à droite : PositionX > largeur de la fenêtre + taille + marge
	// - à gauche : PositionX < 0 - taille - marge
	if p.PositionY > float64(config.General.WindowSizeY)+(2*p.ScaleY+config.General.Dy)+marge ||
		p.PositionY < 0.0-(2*p.ScaleY+config.General.Dy)-marge ||
		p.PositionX > float64(config.General.WindowSizeX)+(2*p.ScaleX+config.General.Dx)+marge ||
		p.PositionX < 0.0-(2*p.ScaleX+config.General.Dx)-marge {

		// La particule est hors du cadre
		return false
	}

	// La particule est encore visible ou suffisamment proche du cadre
	return true
}
