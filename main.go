package main

import (
	"time"

	"github.com/gdamore/tcell/v2"
)

func main() {
	g := newGame()

	t := time.NewTicker(100 * time.Millisecond)
	quit := make(chan struct{})
	ch := make(chan tcell.Event, 10)

	go g.screen.ChannelEvents(ch, quit)

	for {
		if !g.isPaused {
			g.draw()
		}

		select {
		case <-t.C:
			if !g.isOver && !g.isPaused {
				g.updateState()
			}
		case event := <-ch:
			g.handleUserInput(event, quit)
		case <-quit:
			g.screen.Fini()
			return
		}
	}
}
