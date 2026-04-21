package main

func main() {
	// cards := newDeck()
	// cards.saveToFile("my_cards")

	loadedCards := newDeckFromFile("my_cards")
	loadedCards.print()
	// handSize := 5
	// hand, remainingDeck := deal(cards, handSize)

	// hand.print()
	// remainingDeck.print()
	// cards.print()

}
