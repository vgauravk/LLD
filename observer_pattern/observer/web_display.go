package observer

type WebDisplay struct{}

func (w *WebDisplay) Update(temp int){
	println("Web display updated:", temp)
}
