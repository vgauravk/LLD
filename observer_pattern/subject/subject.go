package subject

import "observer_pattern/observer"

type Subject interface {
	Register(o observer.Observer)
	Remove(o observer.Observer)
	Notify()
}
