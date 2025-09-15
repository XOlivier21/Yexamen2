package exam2

import "fmt"

func Hanoi(n int, from, to, aux string) {
    if n == 1 {
        fmt.Printf("Déplacer le disque 1 de %s vers %s\n", from, to)
		
    } else {
        Hanoi(n-1, from, aux, to)
        fmt.Printf("Déplacer le disque %d de %s vers %s\n", n, from, to)
        Hanoi(n-1, aux, to, from)
    }
}