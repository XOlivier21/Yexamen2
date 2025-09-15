package exam2 

func SpecializedAtoi(s string) int{
	max := 0
	actuel := 0

	for i ,r := range s{
		if r >= '0' && r <= '9'{
			actuel = actuel*10 + int(r -'0')
		}
		if (r < '0' || r > '9') || i == len(s)-1{
			if actuel > max{
			max = actuel
		}
		actuel = 0
	}

	}

	return max
}