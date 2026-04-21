package main

func main() {
	cards := newDeck()
	cards.shuffle()
	cards.print()

	// handSize := 5
	// hand, remainingDeck := deal(cards, handSize)

	// hand.print()
	// remainingDeck.print()
	// cards.print()

}
