package main

import (
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"os"
)

type Strategy func(p *Player, opponents []*Player) Action

func RandomStrategy(seed int64) Strategy {
	r := rand.New(rand.NewSource(seed))
	logger := slog.Default()
	return func(p *Player, _ []*Player) Action {
		if v := r.Intn(2); v == 0 {
			logger.Debug(fmt.Sprintf("Player %s hit with score %d", p.Name, p.GetScore()))
			return "HIT"
		}
		logger.Debug(fmt.Sprintf("Player %s stayed with score %d", p.Name, p.GetScore()))
		return "STAY"
	}

}

func ThresholdStrategy(threshold uint8) Strategy {
	logger := slog.Default()
	return func(p *Player, _ []*Player) Action {
		s := p.GetScore()
		if s <= threshold {
			logger.Debug(fmt.Sprintf("Player %s has score %d and threhold %d, hitting", p.Name, s, threshold))
			return "HIT"
		}
		logger.Debug(fmt.Sprintf("Player %s has score %d and threshold %d, staying", p.Name, s, threshold))
		return "STAY"
	}
}

func TerminalPlayerStrategy(r io.Reader) Strategy {
	if r == nil {
		r = os.Stdin
	}
	return func(p *Player, _ []*Player) Action {
		println(fmt.Sprintf("You have a hand of \n%s", p.GetFullHand()))
		println("Enter HIT or STAY")
		for {
			var input Action
			fmt.Fscanln(r, &input)
			if !input.Validate() {
				println("Invalid input, try again")
			} else {
				return input
			}
		}
	}
}
