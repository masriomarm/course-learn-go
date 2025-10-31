package main

type User struct {
	Name string
	Membership
}

type Membership struct {
	MessageCharLimit int
	Type             string
}

func newUser(name string, membershipType string) User {
	// ?
	ret := User{
		Name: name,
		Membership: Membership{
			Type:             membershipType,
			MessageCharLimit: 100,
		},
	}

	if ret.Type == "premium" {
		ret.MessageCharLimit = 1000
	}

	return ret
}
