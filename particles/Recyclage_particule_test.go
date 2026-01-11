package particles

import (
	"testing"
	"project-particles/particle"
)

// TestRecyclage vérifie le bon fonctionnement du mécanisme
// de recyclage des particules.
//
// Le test couvre :
// - l’état initial du recycleur,
// - le retrait lorsque seule la particule sentinelle est présente,
// - l’ajout de particules recyclables,
// - l’ordre de retrait (LIFO, Last-In-First-Out),
// - le retour à l’état sentinelle.
func TestRecyclage(t *testing.T) {

	// Initialisation du recycleur de particules
	r := init_re()

	// Vérifie que le recycleur contient uniquement la sentinelle
	if r.len != 1 {
		t.Fatalf("len attendu = 1 après init, obtenu %d", r.len)
	}

	// Retrait lorsque seule la particule sentinelle est présente
	p, vide := r.enlever()

	// Dans ce cas, vide doit être à true
	if !vide {
		t.Fatalf("vide attendu = true quand une seule particule est présente")
	}

	// La particule retournée ne doit jamais être nil
	// (la sentinelle garantit cette propriété)
	if p == nil {
		t.Fatalf("la particule retournée ne doit jamais être nil")
	}

	// Création de particules à recycler
	p1 := particle.AddSysteme()
	p2 := particle.AddSysteme()

	// Ajout des particules au recycleur
	r.ajout(p1)
	r.ajout(p2)

	// Vérifie que la longueur inclut la sentinelle
	if r.len != 3 {
		t.Fatalf("len attendu = 3 après ajouts, obtenu %d", r.len)
	}

	// Retrait de la dernière particule ajoutée (comportement LIFO)
	p, vide = r.enlever()
	if vide {
		t.Fatalf("vide attendu = false quand des particules sont disponibles")
	}
	if p != p2 {
		t.Fatalf("particule attendue = p2")
	}

	// Retrait de la particule suivante
	p, vide = r.enlever()
	if vide {
		t.Fatalf("vide attendu = false après second retrait")
	}
	if p != p1 {
		t.Fatalf("particule attendue = p1")
	}

	// Dernier retrait : retour à l’état sentinelle
	p, vide = r.enlever()
	if !vide {
		t.Fatalf("vide attendu = true quand seule la sentinelle reste")
	}

	// La sentinelle doit toujours être valide
	if p == nil {
		t.Fatalf("la sentinelle ne doit jamais être nil")
	}
}
