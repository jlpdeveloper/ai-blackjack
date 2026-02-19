package main

import (
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"
)

type WinCounter struct {
	mu sync.Mutex
	m  map[string]int
}

func (wc *WinCounter) Inc(key string) {
	wc.mu.Lock()
	defer wc.mu.Unlock()
	wc.m[key]++
}
func (wc *WinCounter) Print() {
	wc.mu.Lock()
	defer wc.mu.Unlock()
	for k, v := range wc.m {
		println(k, " won ", v, " games")
	}
}
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))
	slog.SetDefault(logger)
	wg := sync.WaitGroup{}
	winCount := WinCounter{
		m:  make(map[string]int),
		mu: sync.Mutex{},
	}
	for i := 0; i < 100; i++ {
		wg.Go(func() {
			logger.Debug(fmt.Sprintf("Playing game %d", i))
			winCount.Inc(PlayGame())
		})
	}
	wg.Wait()
	winCount.Print()

}

func PlayGame() string {
	logger := slog.Default()
	deck := NewDeck()
	deck.Shuffle(time.Now().UnixNano())
	wg := sync.WaitGroup{}
	players := make([]*Player, 2)
	players[0] = &Player{Strategy: RandomStrategy(time.Now().UnixNano()), VisibleCards: []Card{deck.Draw()}, HiddenCards: []Card{deck.Draw()}, Name: "Player"}
	players[1] = &Player{Strategy: ThresholdStrategy(17), VisibleCards: []Card{deck.Draw()}, HiddenCards: []Card{deck.Draw()}, Name: "Computer"}
	logger.Debug("Players initialized, playing turns")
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
	return winner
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
