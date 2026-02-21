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
	//wg := sync.WaitGroup{}
	winCount := WinCounter{
		m:  make(map[string]int),
		mu: sync.Mutex{},
	}
	players := make([]*Player, 3)
	players[2] = &Player{Strategy: NewRandomStrategy(time.Now().UnixNano()), VisibleCards: []Card{}, HiddenCards: []Card{}, Name: "Player2"}
	players[0] = MakeAiPlayer("Player")
	players[1] = &Player{Strategy: NewThresholdStrategy(2), VisibleCards: []Card{}, HiddenCards: []Card{}, Name: "Computer"}
	for i := 0; i < 3; i++ {
		//wg.Go(func() {
		logger.Debug(fmt.Sprintf("Playing game %d", i))
		winCount.Inc(PlayGame(players))
		//})
	}
	//wg.Wait()
	winCount.Print()

}

func MakeAiPlayer(name string) *Player {
	channels := CreateAIExecutor()
	return &Player{Strategy: NewAIPlayerStrategy(channels), VisibleCards: []Card{}, HiddenCards: []Card{}, Name: name}
}

func PlayGame(players []*Player) string {
	logger := slog.Default()
	deck := NewDeck()
	deck.Shuffle(time.Now().UnixNano())
	wg := sync.WaitGroup{}
	for _, player := range players {
		player.AddCard(deck.Draw())
		player.VisibleCards = append(player.VisibleCards, deck.Draw())
	}
	logger.Debug("Players initialized, playing turns")
	for index := range players {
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
