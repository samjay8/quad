package piscine

import "fmt"

func QuadE(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {

			Top := row == 0
			Bot := row == y-1
			Left := col == 0
			Right := col == x-1

			if (Top && Left) || (Bot && Right) {
				fmt.Print("A")
			} else if (Top && Right) || (Bot && Left) {
				fmt.Print("C")
			} else if Top || Bot {
				fmt.Print("B")
			} else if Left || Right {
				fmt.Print("B")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
