package particles

import (
	"container/list"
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
