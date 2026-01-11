package particles

import (
	"project-particles/particle"
)

// Ce fichier définit une structure de liste chaînée utilisée
// pour stocker des particules qui ne sont plus actives et
// qui peuvent être recyclées.
//
// Le modèle utilisé est une pile (LIFO, Last In, First Out).
// Une particule sentinelle est toujours conservée en bas de la pile
// afin de garantir qu’une particule valide puisse être retournée,
// même lorsque la pile est conceptuellement vide.

// elt représente un élément de la liste chaînée.
// Chaque élément contient une particule et un pointeur
// vers l’élément précédent dans la pile.
type elt struct {

	// Pointeur vers l’élément précédent (base de la pile)
	Precedent *elt

	// Particule stockée dans cet élément
	element *particle.Particle
}

// Recyclage représente la pile de particules recyclables.
type Recyclage struct {

	// Tête de la pile (dernier élément ajouté)
	tete *elt

	// Nombre total d’éléments dans la pile
	// (incluant la particule sentinelle)
	len int
}

// init_re initialise la structure de recyclage.
//
// Une particule sentinelle est créée et placée
// en bas de la pile. Cela permet d’éviter les cas
// particuliers liés à une pile vide et garantit
// qu’une particule valide est toujours retournée.
func init_re() Recyclage {

	var r Recyclage

	// Création de l’élément sentinelle
	el := &elt{}
	el.Precedent = nil
	el.element = particle.AddSysteme()

	// Initialisation de la pile
	r.tete = el
	r.len = 1

	return r
}

// ajout ajoute une particule recyclable au sommet de la pile.
//
// La particule devient la nouvelle tête, respectant
// le comportement LIFO, Last In, First Out (pile).
func (l *Recyclage) ajout(p *particle.Particle) {

	// Création d’un nouvel élément
	el := &elt{}
	el.Precedent = l.tete
	el.element = p

	// Mise à jour de la tête
	l.tete = el
	l.len++
}

// enlever retire et retourne une particule recyclable.
//
// Si seule la sentinelle est présente, la fonction retourne :
//   - la particule sentinelle
//   - vide = true
//
// Sinon, elle retourne la particule située en tête de pile
// et vide = false.
func (l *Recyclage) enlever() (p *particle.Particle, vide bool) {

	// Cas où seule la sentinelle est présente
	if l.len <= 1 {
		return l.tete.element, true
	}

	// Récupération de la particule en tête
	temp := l.tete.element

	// Dépiler l’élément
	l.tete = l.tete.Precedent
	l.len--

	return temp, false
}
