package main

import "github.com/01-edu/z01"

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}



func Index(s string, toFind string) int {

	for i := 0; i <= len(s)- len(toFind); i++ {
		for j := 0; j < len(toFind); j++ {
			if s[i+j] == toFind[j]{
				return 0
			}		
		}
	}
	return -1
}


func main() {
	s := "Hello World"
	toFind:= "d"
	// N'oubliez pas d'appeler Index
	if Index(s , toFind) != -1 {
		printStr("FoundMsg")
	} else {
		printStr("NotFoundMsg")
	}
}