package particle

import (
	"math"
	"math/rand"
	"project-particles/config"
)

// Génère la position et la vitesse d'une particule
// selon un générateur circulaire avec vitesse radiale
func GenerateCircleRadial(p *Particle) {

	// Tirage d'un angle aléatoire
	angle := rand.Float64() * 2 * math.Pi

	cx := float64(config.General.CircleCenterX)
	cy := float64(config.General.CircleCenterY)
	r := float64(config.General.CircleRadius)

	// Position sur le cercle
	p.PositionX = cx + r*math.Cos(angle)
	p.PositionY = cy + r*math.Sin(angle)

	// Direction radiale
	dx := p.PositionX - cx
	dy := p.PositionY - cy

	// Normalisation
	length := math.Sqrt(dx*dx + dy*dy)
	dx /= length
	dy /= length

	// Vitesse aléatoire
	speed := float64(rand.Intn(11)) + 3

	p.VitesseX = dx * speed
	p.VitesseY = dy * speed

	p.VitesseInitialeX = p.VitesseX
	p.VitesseInitialeY = p.VitesseY
}

// Générateur rectangulaire simple
func GenerateRectangleContourRadial(p *Particle) {

	x := float64(config.General.RectX)
	y := float64(config.General.RectY)
	w := float64(config.General.RectWidth)
	h := float64(config.General.RectHeight)

	cx := x + w/2
	cy := y + h/2

	side := rand.Intn(4)

	switch side {
	case 0: // Haut
		p.PositionX = x + rand.Float64()*w
		p.PositionY = y
	case 1: // Bas
		p.PositionX = x + rand.Float64()*w
		p.PositionY = y + h
	case 2: // Gauche
		p.PositionX = x
		p.PositionY = y + rand.Float64()*h
	case 3: // Droite
		p.PositionX = x + w
		p.PositionY = y + rand.Float64()*h
	}

	// Direction depuis le centre
	dx := p.PositionX - cx
	dy := p.PositionY - cy

	length := math.Sqrt(dx*dx + dy*dy)
	dx /= length
	dy /= length

	speed := float64(rand.Intn(11)) + 3

	p.VitesseX = dx * speed
	p.VitesseY = dy * speed

	p.VitesseInitialeX = p.VitesseX
	p.VitesseInitialeY = p.VitesseY
}
