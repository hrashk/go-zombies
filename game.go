package main

import (
	"math/rand"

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
	zombies  []*Zombie
	bullets  []*Bullet
	debugMsg string
}

func newGame() *Game {
	g := &Game{
		screen:   newScreen(),
		isPaused: false,
		isOver:   false,
		player:   newPlayer(),
	}
	g.spawnZombie()
	return g
}

func (g *Game) draw() {
	g.screen.Clear()
	g.screen.printString(0, 0, g.debugMsg)

	fo := g.frameOffset()
	g.drawFrame(fo)
	g.player.draw(g.screen, fo)
	for _, z := range g.zombies {
		z.draw(g.screen, fo)
	}
	for _, b := range g.bullets {
		b.draw(g.screen, fo)
	}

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
		} else if !g.isPaused && !g.isOver {
			if ev.Rune() == 'w' {
				g.player.moveUp()
			} else if ev.Rune() == 's' {
				g.player.moveDown()
			} else if ev.Rune() == 'a' {
				g.player.moveLeft()
			} else if ev.Rune() == 'd' {
				g.player.moveRight()
			} else if ev.Key() == tcell.KeyEnter {
				g.fireBullet()
			}
		}
	}
}

func (g *Game) updateState() {
	if g.shouldSpawnZombie() {
		g.spawnZombie()
	}
	g.removeHittingBullets()
	g.updateZombies()
	g.updateBullets()
}

func (g *Game) updateZombies() {
	for _, z := range g.zombies {
		if z.isHittingWall() || z.isHitting(&g.player.GameObject) {
			g.isOver = true
			return
		} else {
			z.move()
		}
	}
}

func (g *Game) updateBullets() {
	for _, b := range g.bullets {
		b.move()
	}
}

func (g *Game) removeHittingBullets() {
	for i, b := range g.bullets {
		if b.isHittingWall() {
			g.bullets = append(g.bullets[:i], g.bullets[i+1:]...)
			i--
			continue
		}
		for j, z := range g.zombies {
			if b.isHitting(&z.GameObject) {
				g.bullets = append(g.bullets[:i], g.bullets[i+1:]...)
				i--
				g.zombies = append(g.zombies[:j], g.zombies[j+1:]...)
				j--
			}
		}
	}
}

func (g *Game) spawnZombie() {
	yPos := rand.Intn(GameFrameHeight - 4)
	g.zombies = append(g.zombies, newZombie(Point{x: GameFrameWidth - 3, y: yPos}))
}

func (g *Game) shouldSpawnZombie() bool {
	return rand.Intn(100) < 5
}

func (g *Game) fireBullet() {
	g.bullets = append(g.bullets, newBullet(Point{x: g.player.points[8].x + 1, y: g.player.points[8].y}))
}
