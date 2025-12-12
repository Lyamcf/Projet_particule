package particles

import (
	"project-particles/config"
)

func (p *Particle) EstDansCadre() bool {
	//Vérifie si la particule est dans le cadre de l'écran (le plus 10 pour la sécurité  )
	marge := 10.0
	if p.PositionY > float64(config.General.WindowSizeY)+(2*p.ScaleY+config.General.Dy)+marge || p.PositionY < 0.0-(2*p.ScaleY+config.General.Dy)-marge || p.PositionX > float64(config.General.WindowSizeX)+(2*p.ScaleX+config.General.Dx)+marge || p.PositionY < 0.0-(2*p.ScaleX+config.General.Dx)-marge {
		return false
	}
	return true

}
