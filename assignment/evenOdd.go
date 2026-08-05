package main

import "fmt"

func main() {
	// even odd
	// pos := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	// for i := range pos {
	// 	if i%2 == 0 {
	// 		fmt.Println(i, " is even")
	// 	} else {
	// 		fmt.Println(i, " is odd")
	// 	}
	// }

	// #2 print 1 to 100
	/* num := 1
	for num <= 100 {
		fmt.Println(num)
		num = num + 1
	} */
	// #3 print only even from 1 to 100
	// evenNum := 2
	// for evenNum <= 100 {
	// 	// if evenNum%2 == 0 {
	// 	fmt.Println(evenNum)
	// 	// }
	// 	evenNum = evenNum + 2
	// }

	// #4 Sum of integers
	// sum := 1
	// total := 0
	// for sum <= 100 {
	// 	total = total + sum
	// 	sum = sum + 1
	// }
	// fmt.Println("the sum is : ", total)

	// #5 largest number in array/slice
	// number := []int{10, 5, 8, 20, 15, 7}
	// maxi := 0
	// for i := range number {
	// 	if number[i] >= maxi {
	// 		maxi = number[i]
	// 	}
	// 	i = i + 1
	// }
	// fmt.Println("the largest number in slice is : ", maxi)

	// #6 count vowels in given string
	name := "golangoa"
	count := 0
	for i := range name {
		if name[i] == 'a' || name[i] == 'e' || name[i] == 'i' || name[i] == 'o' || name[i] == 'u' {
			count++
		}
	}
	fmt.Println("total count of vowel is :", count)
}
