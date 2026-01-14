package piscine

func StrRev(s string) string {
	arr := []rune(s)
	bnrsib := ""
	for i := len(arr) - 1; i >= 0; i-- {
		bnrsib += string(arr[i])
	}
	return bnrsib
}
