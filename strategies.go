package main

import (
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"os"
)

type Strategy func(p *Player, opponents []*Player) Action

func NewRandomStrategy(seed int64) Strategy {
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

func NewThresholdStrategy(threshold uint8) Strategy {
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

func NewTerminalPlayerStrategy(r io.Reader) Strategy {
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

func NewAIPlayerStrategy(channels *Channels) Strategy {
	return func(p *Player, players []*Player) Action {
		if p.GetScore() >= 21 {
			return "STAY"
		}
		prompt := `You are playing a game of blackjack with the following rules:
Face cards are worth 10
Aces are worth 1
Your goal is to get to as close to 21 as possible without going over.	
HIT means to draw another card from the deck and risk going over 21.
STAY means you will not draw another card and your turn will end.
You should play conservatively, but try to get as close to 21 as possible without going over.
You have the following cards:
`
		prompt += p.GetFullHand()
		prompt += `Your opponents have the following cards visible:`
		for i, _ := range players {
			prompt += players[i].Name + ": " + players[i].GetHand()
		}
		prompt += `Your score is ` + fmt.Sprint(p.GetScore()) + "\n"
		prompt += `What would you like to do? HIT or STAY? Return only one of those options and only the word.`
		logger := slog.Default()
		logger.Debug(prompt)
		channels.PromptChan <- prompt
		response := <-channels.ReturnChan
		logger.Debug("AI response: " + response)
		return Action(response)
	}
}
