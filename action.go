package main

import "strings"

type Action string

func (a Action) Validate() bool {
	if strings.ToUpper(string(a)) == "HIT" || strings.ToUpper(string(a)) == "STAY" {
		return true
	}
	return false
}
