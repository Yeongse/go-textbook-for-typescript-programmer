package main

import (
	"errors"
	"fmt"
	"strings"
)

var ErrFormat = errors.New("invalid format")

func parseLine(line string) (key, value string, err error) {
	key, value, ok := strings.Cut(line, "=")
	if !ok || key == "" {
		return "", "", fmt.Errorf("%q: %w", line, ErrFormat)
	}
	return key, value, nil
}

func parse(text string) (map[string]string, error) {
	out := map[string]string{}
	for i, line := range strings.Split(text, "\n") {
		k, v, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		out[k] = v
	}
	return out, nil
}

func main() {
	fmt.Println(parse("host=localhost\nport=8080"))

	_, err := parse("host=localhost\nport")
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrFormat))
}
