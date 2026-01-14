package piscine

import "github.com/01-edu/z01"

func PrintStr(s string) {
	
	arr := []rune(s)
	for w:= 0; w < len(s); w++{
		z01.PrintRune(arr[w])
	}
}
