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

func (obj *GameObject) draw(screen Screen, offset Point) {
	for _, p := range obj.points {
		screen.drawFilledRect(offset.x+p.x, offset.y+p.y, 1, 1, p.symbol)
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

func (p *Player) moveUp() {
	p.speedX = 0
	p.speedY = -1
	p.move()
}

func (p *Player) moveDown() {
	p.speedX = 0
	p.speedY = 1
	p.move()
}

func (p *Player) moveLeft() {
	p.speedX = -1
	p.speedY = 0
	p.move()
}

func (p *Player) moveRight() {
	p.speedX = 1
	p.speedY = 0
	p.move()
}

func (p *Player) move() {
	if p.isHittingWall() {
		return
	}

	for i := range p.points {
		p.points[i].x += p.speedX
		p.points[i].y += p.speedY
	}
}
