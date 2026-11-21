package main

import "fmt"

type Saver interface {
	Save()
}

type Doc struct {
	saved bool
}

func (d *Doc) Save() {
	d.saved = true
}

func main() {
	d := Doc{}
	var s Saver = &d // *Doc は Save を持つ
	s.Save()
	fmt.Println(d.saved)
}
