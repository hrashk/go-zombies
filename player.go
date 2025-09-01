package main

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

	p.GameObject.move()
}
