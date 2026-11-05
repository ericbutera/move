package activity

// Merge preserves positive source evidence when another declaration is absent or false.
// Unknown conditions remain unknown; GPS and equipment brands do not prove outdoor travel.
func (context *Context) Merge(other Context) {
	context.Indoor = positiveEvidence(context.Indoor, other.Indoor)
	context.Virtual = positiveEvidence(context.Virtual, other.Virtual)
	context.Outdoor = positiveEvidence(context.Outdoor, other.Outdoor)
}

func positiveEvidence(current, incoming *bool) *bool {
	if current == nil || (incoming != nil && *incoming) {
		return incoming
	}

	return current
}

// InContext applies the same cycling classification after native and linked metadata mapping.
func (sport Sport) InContext(context Context) Sport {
	if context.Virtual != nil && *context.Virtual && sport == SportRide {
		sport = SportVirtualRide
	}

	if context.Indoor != nil && *context.Indoor && sport.IsCycling() {
		sport = SportIndoorTrainerRide
	}

	return sport
}
