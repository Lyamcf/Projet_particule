package particles

import (
	"container/list"
	"project-particles/config"
)

// System définit un système de particules.
// Pour le moment il ne contient qu'une liste de particules, mais cela peut
// évoluer durant votre projet.
type System struct {
	Content *list.List
}

// Particle définit une particule.
// Elle possède une position, une Vitesse de rotation, une taille, une couleur, une vitesse initial et une
// opacité.
type Particle struct {
	PositionX, PositionY               float64
	Rotation                           float64
	ScaleX, ScaleY                     float64
	ColorRed, ColorGreen, ColorBlue    float64
	Opacity                            float64
	VitesseX, VitesseY                 float64
	VitesseInitialeX, VitesseInitialeY float64
	VitesseRotation                    float64
	Lifetime                           int
}

func (p *Particle) EstDansCadre() bool {
	//Vérifie si la particule est dans le cadre de l'écran (le plus 10 pour la sécurité  )
	if p.PositionY > float64(config.General.WindowSizeY)+(2*p.ScaleY*config.General.Dy)+10 || p.PositionY < 0.0-(2*p.ScaleY*config.General.Dy)-10 || p.PositionX > float64(config.General.WindowSizeX)+(2*p.ScaleX*config.General.Dx)+10 || p.PositionY < 0.0-(2*p.ScaleX*config.General.Dx)-10 {
		return false
	}
	return true

}
