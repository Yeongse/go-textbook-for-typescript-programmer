package a

import "example.com/cycle/b"

func A() string { return "a" + b.B() }
