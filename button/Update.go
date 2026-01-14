package button

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Update vérifie si le bouton est cliqué

func (b *Button) Update() bool {
	// Récupérer la position de la souris
	mx, my := ebiten.CursorPosition()

	// Vérifier si la souris est sur le bouton
	// on compare la position de la souris avec les coordonnées du bouton
	b.IsHovered = mx >= b.X && mx <= b.X+b.W && my >= b.Y && my <= b.Y+b.H

	// Vérifier le clic
	if b.IsHovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return true
	}
	return false
}
