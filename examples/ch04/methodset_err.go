package main

type Saver interface {
	Save()
}

type Doc struct {
	saved bool
}

func (d *Doc) Save() { // ポインタレシーバ
	d.saved = true
}

func main() {
	var s Saver = Doc{} // 値の Doc は Save を持たない
	s.Save()
}
