package main

import (
	"context"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/ollama"
)

type Channels struct {
	PromptChan chan string
	ReturnChan chan string
	CloseChan  chan struct{}
}

func CreateAIExecutor() *Channels {
	channels := &Channels{make(chan string), make(chan string), make(chan struct{})}
	go aiExecutor(channels)
	return channels
}

func aiExecutor(channels *Channels) {
	ctx := context.Background()
	ollamaPlugin := &ollama.Ollama{
		ServerAddress: "http://127.0.0.1:11434",
		Timeout:       60, // Optional field, adjust accordingly
	}
	g := genkit.Init(ctx, genkit.WithPlugins(ollamaPlugin))

	model := ollamaPlugin.DefineModel(g,
		ollama.ModelDefinition{
			Name: "gemma3:270m",
			Type: "generate", // "chat" or "generate"
		},
		&ai.ModelOptions{
			Supports: &ai.ModelSupports{
				Multiturn:  true,
				SystemRole: true,
				Tools:      false,
				Media:      false,
			},
		},
	)

	for {
		select {
		case prompt := <-channels.PromptChan:
			response, err := genkit.GenerateText(ctx, g,
				ai.WithModel(model),
				ai.WithPrompt(prompt))
			if err != nil {
				println(err.Error())
			} else {
				channels.ReturnChan <- response
			}
		case _ = <-channels.CloseChan:
			return
		}
	}
}
