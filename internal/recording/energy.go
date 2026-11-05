package recording

const joulesPerKilocalorie = 4184

// KilocaloriesToJoules retains native metabolic energy in the shared SI unit.
// Mechanical work (FIT TotalWork) is a different quantity and is not a substitute.
func KilocaloriesToJoules(value *float64) *float64 {
	if value = Nonnegative(value); value == nil {
		return nil
	}

	return Nonnegative(new(*value * joulesPerKilocalorie))
}
