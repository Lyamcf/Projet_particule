package particles

import (
	"container/list"
)

// System représente le système principal de gestion des particules.
type System struct {

	// Content contient la liste chaînée des particules actives
	// actuellement gérées par le système.
	Content *list.List

	// RecycledParticles stocke les particules désactivées
	// prêtes à être réutilisées afin de limiter les allocations
	// mémoire et améliorer les performances.
	RecycledParticles *Recyclage
}
