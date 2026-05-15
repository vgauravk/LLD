package main

import (
	"observer_pattern/observer"
	"observer_pattern/subject"
)

func main() {
	weatherStation := &subject.WeatherStation{}

	mobile := &observer.MobileDisplay{}
	web := &observer.WebDisplay{}

	weatherStation.Register(mobile)
	weatherStation.Register(web)

	weatherStation.SetTemperature(100)
}
