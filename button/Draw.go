package button

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

func (b *Button) Draw(screen *ebiten.Image) {
	// On utilise la couleur définie dans le bouton
	drawColor := b.Color

	// Change un peu de couleur quand la souris est dessuse eclairci
	if b.IsHovered {
		drawColor.R = uint8(min(int(b.Color.R)+50, 255))
		drawColor.G = uint8(min(int(b.Color.G)+50, 255))
		drawColor.B = uint8(min(int(b.Color.B)+50, 255))
	}
	// Dessiner le rectangle du bouton
	ebitenutil.DrawRect(screen, float64(b.X), float64(b.Y), float64(b.W), float64(b.H), drawColor)

}
