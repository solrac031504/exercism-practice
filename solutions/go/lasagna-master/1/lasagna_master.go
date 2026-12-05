package lasagnamaster

func PreparationTime(layers []string, prepPerLayer int) int {
	switch prepPerLayer {
	case 0:
		return len(layers) * 2
	default:
		return len(layers) * prepPerLayer
	}
}

func Quantities(layers []string) (noodles int, sauce float64) {
	noodleCount, sauceCount := 0, 0

	for _, layer := range layers {
		switch layer {
		case "noodles":
			noodleCount++
		case "sauce":
			sauceCount++
		}
	}

	noodles = noodleCount * 50
	sauce = float64(sauceCount) * 0.2
	return
}

func AddSecretIngredient(friendIngredients, yourIngredients []string) {
	yourIngredients[len(yourIngredients) - 1] = friendIngredients[len(friendIngredients) - 1]
}

func ScaleRecipe(quantities []float64, portions int) []float64 {
	var newQuantities []float64

	for _, quantity := range quantities {
		newQuantities = append(newQuantities, quantity * float64(portions) / 2.0)
	}

	return newQuantities
}