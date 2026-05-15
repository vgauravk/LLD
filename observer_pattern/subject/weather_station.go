package subject

import "observer_pattern/observer"

type WeatherStation struct {
	observers []observer.Observer
	temp      int
}

func (w *WeatherStation) Register(o observer.Observer) {
	w.observers = append(w.observers, o)
}

func (w *WeatherStation) Remove(o observer.Observer) {
	for i, ob := range w.observers {
		if ob == o {
			w.observers = append(w.observers[:i], w.observers[i+1:]...)
		}
	}
}

func (w *WeatherStation) Notify() {
	for _, ob := range w.observers {
		ob.Update(w.temp)
	}
}

func (w *WeatherStation) SetTemperature(temp int) {
	w.temp = temp
	w.Notify()
}
