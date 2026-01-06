package particles

import(
	"project-particles/config"
)


type elt struct {
	Precedent *particle
	element particle
	
	
}

type Recyclage struct {
	tete *elt 
	len int

}
func (l Recyclage) ajout(p particle){
	var el elt 
	el.Precedent = nil
	if l.int != 0 {
		el.Precedent = l.tete
	}
	el.element = p
	l.tete = el
	l.len++
}

func (l Recyclage) enlever() (p Particle,vide Bool) {
	if l.len == 0 {
		return nil,true
	}
	temp := l.tete.element
	l.tete = el.Precedent
	l.len--
	return temp,false 
}


