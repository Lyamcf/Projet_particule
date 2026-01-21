package particle

import (
	"math"
	"math/rand"
	"testing"

	"project-particles/config"
)

const epsilon = 1e-6

// almostEqual compare deux flottants avec une tolérance epsilon.
// Cette fonction est utilisée pour éviter les erreurs liées
// aux imprécisions de calcul en virgule flottante.
func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < epsilon
}

// TestGenerateCircleRadial_PositionSurCercle vérifie que la particule
// générée par GenerateCircleRadial est positionnée exactement sur
// le cercle de rayon CircleRadius, centré sur la position initiale
// de la particule (ici (0,0)).
func TestGenerateCircleRadial_PositionSurCercle(t *testing.T) {
	config.General.RandomSpawn = true
	config.General.GeneratorType = "circle"
	rand.Seed(42)

	config.General.CircleRadius = 50

	var p Particle // centre = (0,0)
	GenerateCircleRadial(&p)

	cx := 0.0
	cy := 0.0
	r := float64(config.General.CircleRadius)

	dx := p.PositionX - cx
	dy := p.PositionY - cy
	dist := math.Sqrt(dx*dx + dy*dy)

	if !almostEqual(dist, r) {
		t.Fatalf("distance au centre incorrecte: obtenu %f, attendu %f", dist, r)
	}
}

// TestGenerateCircleRadial_VitesseRadialeSortante vérifie que la
// vitesse initiale de la particule est dirigée vers l'extérieur
// du cercle, c'est-à-dire dans la même direction que le vecteur
// allant du centre vers la position de la particule.
func TestGenerateCircleRadial_VitesseRadialeSortante(t *testing.T) {
	config.General.RandomSpawn = true
	config.General.GeneratorType = "circle"
	rand.Seed(42)

	config.General.CircleRadius = 50

	var p Particle
	GenerateCircleRadial(&p)

	dx := p.PositionX
	dy := p.PositionY

	dot := dx*p.VitesseX + dy*p.VitesseY
	if dot <= 0 {
		t.Fatalf("la vitesse n'est pas dirigée vers l'extérieur du cercle")
	}
}

// TestGenerateCircleRadial_NormeVitesse vérifie que la norme de la
// vitesse générée est comprise dans les bornes attendues
// (entre 3 et 13 incluses).
func TestGenerateCircleRadial_NormeVitesse(t *testing.T) {
	config.General.RandomSpawn = true
	config.General.GeneratorType = "circle"
	rand.Seed(42)

	var p Particle
	GenerateCircleRadial(&p)

	speed := math.Sqrt(p.VitesseX*p.VitesseX + p.VitesseY*p.VitesseY)
	if speed < 3 || speed > 13 {
		t.Fatalf("vitesse hors limites: %f", speed)
	}
}

// TestGenerateCircleRadial_VitesseInitiale vérifie que la vitesse
// initiale est correctement stockée dans les champs
// VitesseInitialeX et VitesseInitialeY.
func TestGenerateCircleRadial_VitesseInitiale(t *testing.T) {
	config.General.RandomSpawn = true
	config.General.GeneratorType = "circle"
	rand.Seed(42)

	var p Particle
	GenerateCircleRadial(&p)

	if p.VitesseX != p.VitesseInitialeX || p.VitesseY != p.VitesseInitialeY {
		t.Fatalf("la vitesse initiale n'est pas correctement enregistrée")
	}
}

// TestGenerateRectangleContourRadial_PositionSurContour vérifie que
// la particule est générée strictement sur l'un des côtés du rectangle
// centré sur la position initiale de la particule.
func TestGenerateRectangleContourRadial_PositionSurContour(t *testing.T) {
	config.General.RandomSpawn = true
	config.General.GeneratorType = "rectangle"
	rand.Seed(24)

	config.General.RectWidth = 200
	config.General.RectHeight = 100

	var p Particle // centre = (0,0)
	GenerateRectangleContourRadial(&p)

	w := float64(config.General.RectWidth)
	h := float64(config.General.RectHeight)

	x := -w / 2
	y := -h / 2

	onLeft := almostEqual(p.PositionX, x)
	onRight := almostEqual(p.PositionX, x+w)
	onTop := almostEqual(p.PositionY, y)
	onBottom := almostEqual(p.PositionY, y+h)

	if !(onLeft || onRight || onTop || onBottom) {
		t.Fatalf("la particule n'est pas positionnée sur le contour du rectangle")
	}
}

// TestGenerateRectangleContourRadial_VitesseRadialeSortante vérifie que
// la vitesse initiale est dirigée vers l'extérieur du rectangle,
// depuis son centre géométrique (position initiale de la particule).
func TestGenerateRectangleContourRadial_VitesseRadialeSortante(t *testing.T) {
	config.General.RandomSpawn = true
	config.General.GeneratorType = "rectangle"
	rand.Seed(24)

	config.General.RectWidth = 200
	config.General.RectHeight = 100

	var p Particle
	GenerateRectangleContourRadial(&p)

	dx := p.PositionX
	dy := p.PositionY

	dot := dx*p.VitesseX + dy*p.VitesseY
	if dot <= 0 {
		t.Fatalf("la vitesse n'est pas dirigée vers l'extérieur du rectangle")
	}
}

// TestGenerateRectangleContourRadial_NormeVitesse vérifie que la norme
// de la vitesse générée est comprise dans les bornes attendues
// (entre 3 et 13 incluses).
func TestGenerateRectangleContourRadial_NormeVitesse(t *testing.T) {
	config.General.RandomSpawn = true
	config.General.GeneratorType = "rectangle"
	rand.Seed(24)

	var p Particle
	GenerateRectangleContourRadial(&p)

	speed := math.Sqrt(p.VitesseX*p.VitesseX + p.VitesseY*p.VitesseY)
	if speed < 3 || speed > 13 {
		t.Fatalf("vitesse hors limites: %f", speed)
	}
}

// TestGenerateRadial_StressTest vérifie que les générateurs
// circulaire et rectangulaire restent stables lorsqu'ils sont
// appelés un grand nombre de fois (test de robustesse).
func TestGenerateRadial_StressTest(t *testing.T) {
	config.General.RandomSpawn = true
	config.General.GeneratorType = "rectangle"
	rand.Seed(123)

	config.General.CircleRadius = 50
	config.General.RectWidth = 200
	config.General.RectHeight = 100

	const iterations = 10000

	for i := 0; i < iterations; i++ {
		var p1 Particle
		GenerateCircleRadial(&p1)

		var p2 Particle
		GenerateRectangleContourRadial(&p2)
	}
}

// TestGenerateRadial_AbsenceNaNInf vérifie que les valeurs
// de position et de vitesse générées ne contiennent ni NaN
// ni Inf, ce qui garantit la robustesse numérique.
func TestGenerateRadial_AbsenceNaNInf(t *testing.T) {
	config.General.RandomSpawn = true
	config.General.GeneratorType = "circle"
	rand.Seed(456)

	config.General.CircleRadius = 50
	config.General.RectWidth = 200
	config.General.RectHeight = 100

	var p Particle
	GenerateCircleRadial(&p)

	config.General.GeneratorType = "rectangle"

	values := []float64{
		p.PositionX,
		p.PositionY,
		p.VitesseX,
		p.VitesseY,
		p.VitesseInitialeX,
		p.VitesseInitialeY,
	}

	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("valeur invalide détectée: %v", v)
		}
	}

	GenerateRectangleContourRadial(&p)

	values = []float64{
		p.PositionX,
		p.PositionY,
		p.VitesseX,
		p.VitesseY,
		p.VitesseInitialeX,
		p.VitesseInitialeY,
	}

	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("valeur invalide détectée: %v", v)
		}
	}
}
