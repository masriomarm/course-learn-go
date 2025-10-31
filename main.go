package main

import "fmt"

type authenticationInfo struct {
	username string
	password string
}

// create the method below

func (a authenticationInfo) getBasicAuth() string {
	ret := fmt.Sprintf("Authorization: Basic %v:%v", a.username, a.password)
	return ret
}
