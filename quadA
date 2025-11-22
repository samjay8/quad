package piscine

import "fmt"

func QuadA(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {

			isTop := row == 0
			isBot := row == y-1
			isLeft := col == 0
			isRight := col == x-1

			if (isTop && isLeft) || (isTop && isRight) ||
				(isBot && isLeft) || (isBot && isRight) {
				fmt.Print("o")
			} else if isTop || isBot {
				fmt.Print("-")
			} else if isLeft || isRight {
				fmt.Print("|")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
