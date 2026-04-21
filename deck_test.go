package main

import (
	"os"
	"strings"
	"testing"
)

func TestNewDeck(t *testing.T) {
	d := newDeck()
	if len(d) != 16 {
		t.Errorf("Expected 16 cards, got %d", len(d))
	}

	firstCard := d[0]
	if firstCard != "Ace of Spades" {
		t.Errorf("Expected Ace of Spades, got %s", firstCard)
	}

	lastCard := d[len(d)-1]
	if lastCard != "Four of Clubs" {
		t.Errorf("Expected Four of Clubs, got %s", lastCard)
	}

	counter := map[string]int{
		"Ace":      0,
		"Two":      0,
		"Three":    0,
		"Four":     0,
		"Spades":   0,
		"Diamonds": 0,
		"Hearts":   0,
		"Clubs":    0,
	}

	for _, card := range d {
		for rank := range counter {
			if strings.Contains(card, rank) {
				counter[rank]++
			}
		}
	}

	expected := 4
	for rank, count := range counter {
		if count != expected {
			t.Errorf("Expected %d %s cards, got %d", expected, rank, count)
		}
	}

}

func TestSaveToDeckAndNewDeckFromFile(t *testing.T) {
	fileName := "_deck-testing"
	os.Remove(fileName)

	deck := newDeck()
	deck.saveToFile(fileName)

	loadedDeck := newDeckFromFile(fileName)
	if len(deck) != len(loadedDeck) {
		t.Errorf("Expected %d cards, got %d", len(deck), len(loadedDeck))
	}

	os.Remove(fileName)
}
