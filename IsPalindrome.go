package exam2

func IsPalindrome(s string) bool{
	res := ""
	lst := []rune(s)

	for i := 0; i < len(s); i++ {
		res = string(lst[i]) + res

	}
	return  res == s



}