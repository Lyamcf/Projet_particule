package particle

// Particle définit une particule.
// Elle possède une position, une Vitesse de rotation, une taille, une couleur, une vitesse initiale et une opacité.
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
	Active                             bool
}
