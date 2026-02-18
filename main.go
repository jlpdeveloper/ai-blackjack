package main

import (
	"sync"
	"time"
)

func main() {
	PlayGame()
}

func PlayGame() {
	deck := NewDeck()
	deck.Shuffle(time.Now().UnixNano())
	wg := sync.WaitGroup{}
	players := make([]*Player, 2)
	players[0] = &Player{Strategy: RandomStrategy(time.Now().UnixNano()), VisibleCards: []Card{deck.Draw()}, HiddenCards: []Card{deck.Draw()}, Name: "Player"}
	players[1] = &Player{Strategy: ThresholdStrategy(17), VisibleCards: []Card{deck.Draw()}, HiddenCards: []Card{deck.Draw()}, Name: "Computer"}
	println("Players initialized, playing turns")
	for index, _ := range players {
		opponents := append(players[:index:index], players[index+1:]...)
		wg.Go(func() {
			PlayTurn(players[index], opponents, deck)
		})

	}
	wg.Wait()
	winner := ScoreGame(players)
	if winner == "" {
		winner = "Draw"
	}
	println("The winner is ", winner, "")
}

func PlayTurn(p *Player, opponents []*Player, deck *Deck) {
	for {
		action := p.Strategy(p, opponents)
		if action == "HIT" {
			p.AddCard(deck.Draw())
		} else {
			break
		}
	}
}

func ScoreGame(players []*Player) string {

	winner := ""
	maxScore := uint8(0)
	for _, player := range players {
		score := player.GetScore()
		if score < 22 && score > maxScore {
			winner = player.Name
		}
	}
	return winner
}
