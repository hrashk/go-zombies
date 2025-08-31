package main

type Point struct {
	x, y   int
	symbol rune
}

type GameObject struct {
	points         []Point
	speedX, speedY int
}

type Player struct {
	GameObject
}

func newPlayer() *Player {
	return &Player{GameObject{points: []Point{
		{1, 5, '0'},
		{1, 6, '|'},
		{1, 7, '|'},
		{0, 8, '/'},
		{2, 8, '\\'},
		{2, 7, '/'},
		{2, 6, '_'},
		{3, 6, '_'},
		{4, 6, '_'},
	}}}
}

func (s *GameObject) draw(screen Screen, offset Point) {
	for _, p := range s.points {
		screen.drawFilledRect(offset.x+p.x, offset.y+p.y, 1, 1, p.symbol)
	}
}
