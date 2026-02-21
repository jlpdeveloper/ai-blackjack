# AI Blackjack Simulator
This is a simple blackjack simulator written in Go. It was created as a refresher for Go and was inspired by
[Integrate LLMs with Python](https://learning.oreilly.com/live-events/integrate-llms-with-python/0642572015042/). It was a simple, fun project to work on. 

## Simplified Rules
- An Ace can only be worth 1
- The first player to reach 21 wins, based on position in the []Player slice

## Strategies Implemented
- Threshold Strategy: This strategy will always hit if the sum of the cards is less than the provided threshold.
- Random Strategy: This strategy will randomly decide to hit or stand based on a probability threshold.
- Terminal Player Strategy: This strategy will prompt the user for input to decide whether to hit or stay.
- AI Player Strategy: This strategy will use an AI model to decide whether to hit or stay.

## Notes
- Ollama was used to run the AI models for this project.

Each "player" would originally play their turn concurrently via goroutines. I played around with this and the order of
the players to see if that would give the AI an advantage, but most games ended with a bust. 

## Key Takeaways
- Pointers are very easy to make mistakes with. I saw this when I passed in `[]*Player` to the PlayGame function, which caused scores to balloon.
- Goroutines can also be tricky to use correctly.
- The AI executor mimics a coroutine in Python and is an interesting way to isolate the AI code from the main program.


## Results
The first model I tried was `llama3.1:latest`, which performed poorly. It would always hit, regardless of the hand.
I then moved to `gemma3:270m`, which did perform better, but overall these models did not perform better than the threshold strategy.

I ran the simulations for 50 games (mainly to not overtax my GPU). 
| Strategy | Wins |
| --- | --- |
| Threshold Strategy | 26 |
| Random Strategy | 9 |
| AI Player Strategy | 15 |

