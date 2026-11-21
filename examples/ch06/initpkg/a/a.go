package a

import (
	"fmt"

	"example.com/initpkg/b"
)

func init() { fmt.Println("a の init") }

func Name() string { return "a+" + b.Name() }
