package exam2


func PrintFirstAndLastRune(s string) string {

	lst := []rune(s)
	first := string(lst[0])
	last := string(lst[len(lst)-1])

	return first + last + "\n"

}