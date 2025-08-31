package main

type Point struct {
	x, y   int
	symbol rune
}

type GameObject struct {
	parts          []Point
	speedX, speedY int
}

func (s *GameObject) draw(screen Screen, offset Point) {
	for _, p := range s.parts {
		screen.drawFilledRect(offset.x+p.x, offset.y+p.y, 1, 1, p.symbol)
	}
}
