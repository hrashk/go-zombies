package main

import (
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
)

type Screen struct {
	tcell.Screen
}

func newScreen() Screen {
	ts, e := tcell.NewScreen()
	if e != nil {
		fmt.Fprintf(os.Stderr, "%v\n", e)
		os.Exit(1)
	}
	if e := ts.Init(); e != nil {
		fmt.Fprintf(os.Stderr, "%v\n", e)
		os.Exit(1)
	}

	defStyle := tcell.StyleDefault.
		Background(tcell.ColorBlack).
		Foreground(tcell.ColorWhite)
	ts.SetStyle(defStyle)

	return Screen{ts}
}

func (s Screen) printString(x, y int, str string) {
	for _, c := range str {
		s.SetContent(x, y, c, nil, tcell.StyleDefault)
		x += 1
	}
}

func (s Screen) drawFilledRect(x, y, width, height int, ch rune) {
	for dx := range width {
		for dy := range height {
			s.SetContent(x+dx, y+dy, ch, nil, tcell.StyleDefault)
		}
	}
}

func (s Screen) drawRect(x, y, width, height int, ch rune) {
	for dx := range width {
		s.SetContent(x+dx, y, ch, nil, tcell.StyleDefault)
	}
	for dx := range width {
		s.SetContent(x+dx, y+height-1, ch, nil, tcell.StyleDefault)
	}
	for dy := range height {
		s.SetContent(x, y+dy, ch, nil, tcell.StyleDefault)
	}
	for dy := range height {
		s.SetContent(x+width-1, y+dy, ch, nil, tcell.StyleDefault)
	}
}
