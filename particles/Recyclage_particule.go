package particles

import(
	"project-particles/particle"
)
// Dans ce fichier on defini une structure de liste chainé permettant de stocker des particule qui ne sont plus utilisé et qui peuvent etre recycler
// on utilise une liste chainé pour stocker les valeur et on utilise donc un model de pile
// on garde toujours un element en bas de la pile permettant de pouvoir retourner une particule sans important quand la liste et vide et pas besoin donc d'en ajouter une nouvelle 



type elt struct {
	Precedent *elt
	element *particle.Particle
	
	
}

type Recyclage struct {
	tete *elt 
	len int

}
func init_re() Recyclage {
	//Permet d'initialiser la liste chainé de particule recyclable avec une particule vide en bas de la pile
	var r Recyclage	

	el := &elt{}
	
	el.Precedent = nil
	el.element = particle.AddSysteme()
	r.tete = el
	r.len = 1
	return r
}
func (l *Recyclage) ajout(p *particle.Particle){
	// permet d'ajouter une particule a la liste chainé de particule recyclable
	el := &elt{}
	el.Precedent = l.tete
	el.element = p
	l.tete = el
	l.len++
}

func (l *Recyclage) enlever() (p *particle.Particle,vide bool) {
	// permet de retourner une particuule qui peu etre recycler si il n'y en a pas retour le boeen vaut true et la particule 1 de la liste chainé qui est une particule vide 

	if l.len <=1  {
		return l.tete.element,true
	}
	temp := l.tete.element
	l.tete = l.tete.Precedent
	l.len--
	return temp,false 
}

