package main

import (
	"math/rand"
)

type Strategy func(p *Player, opponents []*Player) Action

func RandomStrategy(seed int64) Strategy {
	r := rand.New(rand.NewSource(seed))
	return func(p *Player, _ []*Player) Action {
		if v := r.Intn(2); v == 0 {
			println("Player", p.Name, " hit with score ", p.GetScore(), "")
			return "HIT"
		}
		println("Player", p.Name, " stayed with score ", p.GetScore(), "")
		return "STAY"
	}

}

func ThresholdStrategy(threshold uint8) Strategy {
	return func(p *Player, _ []*Player) Action {
		s := p.GetScore()
		if s <= threshold {
			println("Player ", p.Name, " has score ", s, " and threshold ", threshold, ", hitting")
			return "HIT"
		}
		println("Player ", p.Name, " has score ", s, " and threshold ", threshold, ", staying")
		return "STAY"
	}
}
