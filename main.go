package main

import "errors"

func getUserMap(names []string, phoneNumbers []int) (map[string]user, error) {
	// ?
	ret := make(map[string]user)
	if len(names) != len(phoneNumbers) {
		return nil, errors.New("invalid sizes")
	}

	for indx, name := range names {
		tempUser := user{name, phoneNumbers[indx]}
		ret[name] = tempUser
	}

	return ret, nil
}

type user struct {
	name        string
	phoneNumber int
}
