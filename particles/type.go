package particles

import (
	"container/list"
)

// System définit un système de particules.
// Le système contient une liste de particules actives et un gestionnaire de recyclage de particules.

type System struct {
	Content *list.List

	RecycledParticles *Recyclage
}
