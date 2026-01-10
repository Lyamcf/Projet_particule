package button

import "image/color"

// Button représente un bouton cliquable dans l'interface utilisateur.
// Il contient les informations nécessaires pour dessiner le bouton et
// gérer son état (survolé ou non).
type Button struct {
	X, Y, W, H int
	Label      string
	IsHovered  bool
	Color      color.RGBA
}
