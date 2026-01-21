package particle

import (
	"testing"

	"project-particles/config"
)

// TestEstDansCadre_ParticuleDansFenetre vérifie que la méthode
// EstDansCadre retourne true lorsque la particule est clairement
// positionnée à l'intérieur de la fenêtre.
func TestEstDansCadre_ParticuleDansFenetre(t *testing.T) {

	p := &Particle{
		PositionX: float64(config.General.WindowSizeX) / 2,
		PositionY: float64(config.General.WindowSizeY) / 2,

		ScaleX: 1.0,
		ScaleY: 1.0,
	}

	if !p.EstDansCadre() {
		t.Fatal("la particule est dans la fenêtre mais EstDansCadre retourne false")
	}
}

// TestEstDansCadre_ParticuleHorsFenetreDroite vérifie que la méthode
// EstDansCadre retourne false lorsque la particule dépasse largement
// la limite droite de la fenêtre.
func TestEstDansCadre_ParticuleHorsFenetreDroite(t *testing.T) {

	// Dépassement volontaire très large pour éviter toute ambiguïté
	p := &Particle{
		PositionX: float64(config.General.WindowSizeX) + 100,
		PositionY: float64(config.General.WindowSizeY) / 2,

		ScaleX: 1.0,
		ScaleY: 1.0,
	}

	if p.EstDansCadre() {
		t.Fatal("la particule est hors de la fenêtre (droite) mais EstDansCadre retourne true")
	}
}

// TestEstDansCadre_ParticuleHorsFenetreBas vérifie que la méthode
// EstDansCadre retourne false lorsque la particule dépasse
// la limite inférieure de la fenêtre.
func TestEstDansCadre_ParticuleHorsFenetreBas(t *testing.T) {

	p := &Particle{
		PositionX: float64(config.General.WindowSizeX) / 2,
		PositionY: float64(config.General.WindowSizeY) + 100,

		ScaleX: 1.0,
		ScaleY: 1.0,
	}

	if p.EstDansCadre() {
		t.Fatal("la particule est hors de la fenêtre (bas) mais EstDansCadre retourne true")
	}
}

// TestEstDansCadre_MargeDeSecurite vérifie qu'une particule légèrement
// en dehors de la fenêtre reste considérée dans le cadre grâce à la marge.
func TestEstDansCadre_MargeDeSecurite(t *testing.T) {

	// Position légèrement hors de l'écran (moins que la marge de 10)
	p := &Particle{
		PositionX: float64(config.General.WindowSizeX) + 5,
		PositionY: float64(config.General.WindowSizeY) / 2,

		ScaleX: 1.0,
		ScaleY: 1.0,
	}

	if !p.EstDansCadre() {
		t.Fatal("la particule est dans la marge de sécurité mais EstDansCadre retourne false")
	}
}

// TestEstDansCadre_InfluenceTaille vérifie que la taille de la particule
// influence correctement la détection de sortie du cadre.
// Une grande particule dispose d'une tolérance plus large qu'une petite.
func TestEstDansCadre_InfluenceTaille(t *testing.T) {

	posX := float64(config.General.WindowSizeX) + 15
	posY := float64(config.General.WindowSizeY) / 2

	// Petite particule : tolérance faible → hors cadre
	small := &Particle{
		PositionX: posX,
		PositionY: posY,
		ScaleX:    1.0,
		ScaleY:    1.0,
	}

	// Grande particule : tolérance large → encore dans le cadre
	large := &Particle{
		PositionX: posX,
		PositionY: posY,
		ScaleX:    20.0,
		ScaleY:    20.0,
	}

	if small.EstDansCadre() {
		t.Fatal("la petite particule devrait être hors du cadre")
	}

	if !large.EstDansCadre() {
		t.Fatal("la grande particule devrait être encore dans le cadre")
	}
}

// TestEstDansCadre_LimiteExacte vérifie le comportement de EstDansCadre
// lorsque la particule se situe exactement sur la limite théorique du cadre.
func TestEstDansCadre_LimiteExacte(t *testing.T) {

	scaleX := 1.0
	scaleY := 1.0
	marge := 10.0

	limiteX := float64(config.General.WindowSizeX) +
		(2*scaleX + config.General.Dx) + marge

	p := &Particle{
		PositionX: limiteX,
		PositionY: float64(config.General.WindowSizeY) / 2,
		ScaleX:    scaleX,
		ScaleY:    scaleY,
	}

	// À la limite exacte, la particule est encore considérée dans le cadre
	if !p.EstDansCadre() {
		t.Fatal("la particule est à la limite exacte mais EstDansCadre retourne false")
	}

	// Juste après la limite
	p.PositionX += 0.1

	if p.EstDansCadre() {
		t.Fatal("la particule dépasse la limite mais EstDansCadre retourne true")
	}
}
