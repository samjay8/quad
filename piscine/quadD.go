package piscine

import "github.com/01-edu/z01"

func QuadD(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {

			Top := row == 0
			Bot := row == y-1
			Left := col == 0
			Right := col == x-1

			if (Top && Left) || (Bot && Left) {
				z01.PrintRune('A')
			} else if (Top && Right) || (Bot && Right) {
				z01.PrintRune('C')
			} else if Top || Bot {
				z01.PrintRune('B')
			} else if Left || Right {
				z01.PrintRune('B')
			} else {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}
}
