package main

import (
	exam2 "sum"
)

func main() {


	/*/ EXO 1
	
	println(exam2.PrintFirstAndLastRune("Hello World"))
	println(exam2.PrintFirstAndLastRune("Le"))
	println(exam2.PrintFirstAndLastRune("Golang"))
	println(exam2.PrintFirstAndLastRune("est un"))
	
	/*/

	/*/ EXO 2

	println(exam2.CreateSentence([]string{"Bonjour", "à" , "tous"}))
	println(exam2.CreateSentence([]string{"Go", "est" , "cool"}))
	println(exam2.CreateSentence([]string{}))

	/*/

	/*/ EXO 3


	println(exam2.IsPalindrome("radar"))
	println(exam2.IsPalindrome("level"))
	println(exam2.IsPalindrome("palindrome"))
	println(exam2.IsPalindrome("kayak"))
	println(exam2.IsPalindrome("hello"))
	println(exam2.IsPalindrome("123"))
	println(exam2.IsPalindrome("121"))
	/*/

	/*/ EXO 5

	println(exam2.SpecializedAtoi("str123ing45"))
	println(exam2.SpecializedAtoi("abc98def123456ghi7"))
	println(exam2.SpecializedAtoi("ab12cd34ef"))
	println(exam2.SpecializedAtoi("abc"))
	println(exam2.SpecializedAtoi("99hello100world"))

	/*/

	/*/ EXO 6

	fmt.Printf("%.4f\n", exam2.CercleArea(3 , 4))
	fmt.Printf("%.4f\n", exam2.CercleArea(6 , 8))
	fmt.Printf("%.4f\n", exam2.CercleArea(5 , 12))
	fmt.Printf("%.4f\n", exam2.CercleArea(2 , 3))

	/*/

	exam2.Hanoi(3, "A", "C", "B")

	



}
