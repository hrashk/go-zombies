package main

import (
	"github.com/gdamore/tcell/v2"
)

const GameFrameWidth = 80
const GameFrameHeight = 25
const GameFrameSymbol = '║'

type Game struct {
	screen   Screen
	isPaused bool
	isOver   bool
	player   *Player
}

func newGame() *Game {
	g := &Game{newScreen(), false, false, newPlayer()}

	return g
}

func (g *Game) draw() {
	g.screen.Clear()

	fo := g.frameOffset()
	g.drawFrame(fo)
	g.player.draw(g.screen, fo)

	if g.isOver {
		g.showGameOver()
	}
	g.screen.Show()
}

func (g *Game) drawFrame(offset Point) {
	g.screen.drawRect(offset.x-1, offset.y-1,
		GameFrameWidth+2, GameFrameHeight+2, GameFrameSymbol)
}

func (g *Game) frameOffset() Point {
	w, h := g.screen.Size()
	return Point{w/2 - GameFrameWidth/2, h/2 - GameFrameHeight/2, GameFrameSymbol}
}

func (g *Game) showGameOver() {
	w, h := g.screen.Size()
	g.screen.printString(w/2-7, h/2, "GAME OVER!!!")
	g.screen.printString(w/2-7, h/2+1, "YOU LOSE!!")
}

func (g *Game) handleUserInput(event tcell.Event, quit chan struct{}) {
	switch ev := event.(type) {
	case *tcell.EventKey:
		if ev.Rune() == 'q' {
			close(quit)
		} else if ev.Rune() == ' ' {
			g.isPaused = !g.isPaused
		} else if ev.Rune() == 'w' {
			g.player.moveUp()
		} else if ev.Rune() == 's' {
			g.player.moveDown()
		} else if ev.Rune() == 'a' {
			g.player.moveLeft()
		} else if ev.Rune() == 'd' {
			g.player.moveRight()
		}
	}
}

func (g *Game) updateState() {
}
