package allergies

import "slices"

var allergens = []string{"eggs", "peanuts", "shellfish", "strawberries", "tomatoes", "chocolate", "pollen", "cats"}

func Allergies(allergies uint) []string {
	allergenList := []string{}
	tracker := 0
	for i := uint(1); i < 256; i *= 2 {
		if allergies&i != 0 {
			allergenList = append(allergenList, allergens[tracker])
		}
		tracker++
	}
	return allergenList
}

func AllergicTo(allergies uint, allergen string) bool {
	return slices.Contains(Allergies(allergies), allergen)
}
