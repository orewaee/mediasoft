package main

import "fmt"

func romanToInt(s string) int {
	vals := map[byte]int{
		'I': 1,
		'V': 5,
		'X': 10,
		'L': 50,
		'C': 100,
		'D': 500,
		'M': 1000,
	}

	sum := 0
	for i := 0; i < len(s); i++ {
		if i+1 < len(s) && vals[s[i]] < vals[s[i+1]] {
			sum -= vals[s[i]]
		} else {
			sum += vals[s[i]]
		}
	}

	return sum
}

func main() {
	var s string
	fmt.Scanln(&s)
	fmt.Println(romanToInt(s))
}
