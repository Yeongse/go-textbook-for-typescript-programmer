package b

import "example.com/cycle/a"

func B() string { return "b" + a.A() }
