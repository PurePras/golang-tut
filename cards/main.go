package main

// import "fmt"

// import "fmt"
func main() {
	// cards := newDeck()
	// // cards.saveToFile("my_cards")
	// cards := newDeckFromFile("my_cards")
	// cards.print()
	cards := newDeck()
	cards.shuffle()
	cards.print()
}

// func main() {
// 	// var cards string = "Ace of Spades"
// 	// cards := "Ace of Spades" // to initialize a new var
// 	// cards := newCards()
// 	// fmt.Println(cards)
// 	// fmt.Println(newCards())

// 	// slice
// 	// cards := []string{"cardA", newCards(), newCards(), "cardB"}
// 	cards := deck{"cardAb", newCards()}
// 	cards = append(cards, "cardC")
// 	// fmt.Println(cards)
// 	// for i, card := range cards {
// 	// 	fmt.Println(i, card)
// 	// }
// 	cards.print()
// }
// func newCards() string {
// 	return "Five of diamonds"
// }
