package main

import "fmt"

func main() {
	// var colors map[string]int
	// colors = map[string]int{
	// 	"red":   1,
	// 	"green": 0,
	// }
	// var colors map[string]string
	// colors = map[string]string{
	// 	"red":   "#ff0000",
	// 	"green": "#4bf745",
	// }
	// colors := make(map[int]string)
	// colors[10] = "#ffffff"
	// delete(colors, 1)
	// fmt.Println(colors)
	colors := map[string]string{
		"red":   "#ff0000",
		"green": "#4bf745",
		"white": "#ffffff",
	}
	printMap(colors)
}
func printMap(c map[string]string) {
	for color, hex := range c {
		fmt.Println("hex code for", color, " is ", hex)
	}
}
