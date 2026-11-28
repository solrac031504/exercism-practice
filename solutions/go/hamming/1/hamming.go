package hamming

import "errors"

func Distance(a, b string) (int, error) {
	var dist int

    if len(a) != len(b) {
        return -1, errors.New("Strings are not of same length")
    }

    runes := []rune(b)

    for i, r := range a {
        if r != runes[i] {
            dist++
        }
    }

    return dist, nil
}
