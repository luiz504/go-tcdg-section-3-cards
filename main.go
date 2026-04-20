package main

import "fmt"

func main() {
	cards := newDeck()
	// handSize := 5
	// hand, remainingDeck := deal(cards, handSize)

	// hand.print()
	// remainingDeck.print()
	// cards.print()
	fmt.Print(cards.toString())
}
