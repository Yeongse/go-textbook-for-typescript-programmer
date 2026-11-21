package main

type User struct {
	Name string
	Age  int
}

func newUser(name string) *User {
	u := User{Name: name}
	return &u
}

func older(u User) User {
	u.Age++
	return u
}

func names(users []User) []string {
	out := make([]string, 0, len(users))
	for _, u := range users {
		out = append(out, u.Name)
	}
	return out
}

func total(users []User) int {
	sum := 0
	for i := range users {
		p := &users[i]
		sum += p.Age
	}
	return sum
}

func main() {
	u := newUser("alice")
	users := []User{older(*u)}
	println(len(names(users)), total(users))
}
