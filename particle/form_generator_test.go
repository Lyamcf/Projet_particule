package particle

import (
	"math"
	"math/rand"
	"testing"

	"project-particles/config"
)

const epsilon = 1e-6

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < epsilon
}

func TestGenerateCircleRadial(t *testing.T) {
	rand.Seed(42)

	config.General.SpawnX = 100
	config.General.SpawnY = 100
	config.General.CircleRadius = 50

	var p Particle
	GenerateCircleRadial(&p)

	cx := float64(config.General.SpawnX)
	cy := float64(config.General.SpawnY)
	r := float64(config.General.CircleRadius)

	// Distance au centre = rayon
	dx := p.PositionX - cx
	dy := p.PositionY - cy
	dist := math.Sqrt(dx*dx + dy*dy)

	if !almostEqual(dist, r) {
		t.Fatalf("distance au centre incorrecte: got %f, want %f", dist, r)
	}

	// Vitesse radiale (produit scalaire positif)
	dot := dx*p.VitesseX + dy*p.VitesseY
	if dot <= 0 {
		t.Fatalf("la vitesse n'est pas radiale sortante")
	}

	// Norme de la vitesse
	speed := math.Sqrt(p.VitesseX*p.VitesseX + p.VitesseY*p.VitesseY)
	if speed < 3 || speed > 13 {
		t.Fatalf("vitesse hors limites: %f", speed)
	}

	// Vitesse initiale correctement sauvegardée
	if p.VitesseX != p.VitesseInitialeX || p.VitesseY != p.VitesseInitialeY {
		t.Fatalf("vitesse initiale incorrectement stockée")
	}
}

func TestGenerateRectangleContourRadial(t *testing.T) {
	rand.Seed(24)

	config.General.RectWidth = 200
	config.General.RectHeight = 100

	var p Particle
	GenerateRectangleContourRadial(&p)

	x := float64(config.General.SpawnX)
	y := float64(config.General.SpawnY)
	w := float64(config.General.RectWidth)
	h := float64(config.General.RectHeight)

	// Vérifie que la particule est sur le contour
	onLeft := almostEqual(p.PositionX, x)
	onRight := almostEqual(p.PositionX, x+w)
	onTop := almostEqual(p.PositionY, y)
	onBottom := almostEqual(p.PositionY, y+h)

	if !(onLeft || onRight || onTop || onBottom) {
		t.Fatalf("la particule n'est pas sur le contour du rectangle")
	}

	// Direction radiale depuis le centre
	cx := x + w/2
	cy := y + h/2

	dx := p.PositionX - cx
	dy := p.PositionY - cy

	dot := dx*p.VitesseX + dy*p.VitesseY
	if dot <= 0 {
		t.Fatalf("la vitesse n'est pas dirigée vers l'extérieur")
	}

	// Norme de la vitesse
	speed := math.Sqrt(p.VitesseX*p.VitesseX + p.VitesseY*p.VitesseY)
	if speed < 3 || speed > 13 {
		t.Fatalf("vitesse hors limites: %f", speed)
	}
}
