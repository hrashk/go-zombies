package main

type Bullet struct {
	GameObject
}

func newBullet(offset Point) *Bullet {
	return &Bullet{GameObject{points: []Point{
		{offset.x, offset.y, '*'},
	}, speedX: 1, speedY: 0}}
}
