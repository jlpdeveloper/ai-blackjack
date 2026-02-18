package main

import "testing"

func TestRandomStrategy(t *testing.T) {
	random := RandomStrategy(0)
	hasStayed := false
	hasHit := false
	for i := 0; i < 100; i++ {
		action := random(nil, nil)
		switch action {
		case "STAY":
			hasStayed = true
		case "HIT":
			hasHit = true
		}
	}
	if !hasHit || !hasStayed {
		t.Error("random strategy failed")
	}
}
