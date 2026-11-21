package prof

import "regexp"

// CountValidSlow は、形の正しいメールアドレスを数える。
func CountValidSlow(addrs []string) int {
	n := 0
	for _, a := range addrs {
		re := regexp.MustCompile(`^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)
		if re.MatchString(a) {
			n++
		}
	}
	return n
}

var emailRe = regexp.MustCompile(`^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)

// CountValidFast は、組み立て済みの正規表現を使い回す。
func CountValidFast(addrs []string) int {
	n := 0
	for _, a := range addrs {
		if emailRe.MatchString(a) {
			n++
		}
	}
	return n
}
