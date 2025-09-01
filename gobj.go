package main

type Point struct {
	x, y   int
	symbol rune
}

type GameObject struct {
	points         []Point
	speedX, speedY int
}

func (obj *GameObject) draw(screen Screen, offset Point) {
	for _, p := range obj.points {
		screen.drawFilledRect(offset.x+p.x, offset.y+p.y, 1, 1, p.symbol)
	}
}

func (p *GameObject) move() {
	for i := range p.points {
		p.points[i].x += p.speedX
		p.points[i].y += p.speedY
	}
}

func (obj *GameObject) isHittingWall() bool {
	for _, p := range obj.points {
		if p.x+obj.speedX < 0 || p.x+obj.speedX >= GameFrameWidth {
			return true
		}
		if p.y+obj.speedY < 0 || p.y+obj.speedY >= GameFrameHeight {
			return true
		}
	}
	return false
}

func (obj *GameObject) isHitting(other *GameObject) bool {
	for _, p := range obj.points {
		for _, q := range other.points {
			if (p.x == q.x && p.y == q.y) ||
				(p.x+obj.speedX == q.x+other.speedX && p.y+obj.speedY == q.y+other.speedY) {
				return true
			}
		}
	}
	return false
}
