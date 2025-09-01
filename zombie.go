package main

type Zombie struct {
	GameObject
}

func newZombie(offset Point) *Zombie {
	return &Zombie{GameObject{points: []Point{
		{offset.x + 1, offset.y + 0, '0'},
		{offset.x + 1, offset.y + 1, '|'},
		{offset.x + 0, offset.y + 1, '\\'},
		{offset.x + 1, offset.y + 2, '|'},
		{offset.x + 0, offset.y + 3, '/'},
		{offset.x + 2, offset.y + 3, '\\'},
	}, speedX: -1, speedY: 0}}
}
