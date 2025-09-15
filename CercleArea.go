package exam2


func sqrt(nb int) int{
	if nb < 0 {
		return -1
	}
	res := 0
	for (res +1)*(res+1) <= nb{
		res++
	}
	return res


}



func CercleArea(a, b int) float64 {

		
	if a <= 0 || b <= 0 {
		println("Veuillez mettre des longueurs valides")

	}
	cs := a*a + b*b
	c := sqrt(cs)

	r := float64(c) / 2
	A := 3.14 * r * r

	return A


}