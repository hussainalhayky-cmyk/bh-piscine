package piscine

import "github.com/01-edu/z01"

func PrintComb() {
	for i := '0'; i <= '7'; i++ {
		for y := i + 1; y <= '8'; y++ {
			for k := y + 1; k <= '9'; k++ {
				z01.PrintRune(i)
				z01.PrintRune(y)
				z01.PrintRune(k)
				if i == '7' && y == '8' && k == '9' {
					z01.PrintRune('\n')
				} else {
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}

			}
		}
	}
}
