package blackjack

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	values := map[string]int {
		"ace": 11,
		"two": 2,
		"three": 3,
		"four": 4,
		"five": 5,
		"six": 6,
		"seven": 7,
		"eight": 8,
		"nine": 9,
		"ten": 10,
		"jack": 10,
		"queen": 10,
		"king": 10,
	}

	val, exists := values[card]

	if exists {
		return val
	} else {
		return 0
	}
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {
	val1 := ParseCard(card1)
	val2 := ParseCard(card2)
	dealerVal := ParseCard(dealerCard)

	handVal := val1 + val2

	switch {
	case card1 == "ace" && card2 == "ace":
		return "P"
	case handVal == 21:
		if dealerVal >= 10 {
			return "S"
		} else {
			return "W"
		}
	case handVal >= 17 && handVal <= 20:
		return "S"
	case handVal >= 12 && handVal <= 16:
		if dealerVal >= 7 {
			return "H"
		} else {
			return "S"
		}
	case handVal <= 11:
		return "H"
	default:
		return "H"
	}
}
