package observer

import "fmt"

type MobileDisplay struct{}

func (m *MobileDisplay) Update(temp int) {
	fmt.Println("Mobile display updated:", temp)
}
