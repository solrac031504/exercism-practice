package thefarm

import (
	"errors";
	"fmt";
	"strconv"
)

type InvalidCowsError struct {
	message string
	details string
}

func (e *InvalidCowsError) Error() string {
	return fmt.Sprintf("%s cows are invalid: %s", e.details, e.message)
}

func DivideFood(calculator FodderCalculator, cows int) (float64, error) {
	amount, err := calculator.FodderAmount(cows)
	if err != nil {
		return 0.0, err
	}

	factor, err := calculator.FatteningFactor()
	if err != nil {
		return 0.0, err
	}

	return amount * factor / float64(cows), nil
}

func ValidateInputAndDivideFood(calculator FodderCalculator, cows int) (float64, error) {
	if cows > 0 {
		return DivideFood(calculator, cows)
	} else {
		return 0.0, errors.New("invalid number of cows")
	}
}

func ValidateNumberOfCows(cows int) error {
	if cows < 0 {
		return &InvalidCowsError {
			message: "there are no negative cows",
			details: strconv.Itoa(cows),
		}
	} else if cows == 0 {
		return &InvalidCowsError {
			message: "no cows don't need food",
			details: strconv.Itoa(cows),
		}
	} else {
		return nil
	}
}