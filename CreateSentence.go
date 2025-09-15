package exam2


func CreateSentence(words []string) string{
	res := ""

	for i := 0; i < len(words); i++ {
		res += " " + string(words[i])

	}
	
	return res + "\n"

}