package particles

import (
	"container/list"
	"project-particles/config"
	"project-particles/particle"
)

// NewSystem crée et initialise un nouveau système de particules.
//
// Le système est prérempli avec un nombre de particules égal à
// la valeur définie dans la configuration globale.
// Une structure de recyclage est également initialisée afin
// d’optimiser les allocations mémoire.
func NewSystem() System {

	// Création de la liste chaînée qui contiendra les particules actives
	l := list.New()

	// Initialisation de la structure de recyclage des particules
	r := init_re()

	// Création et ajout des particules initiales dans le système
	for i := 0; i < config.General.InitNumParticles; i++ {
		l.PushFront(particle.AddSysteme())
	}

	// Retourne un système de particules entièrement initialisé
	return System{
		Content:           l,
		RecycledParticles: &r,
	}
}
