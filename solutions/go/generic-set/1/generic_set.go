package genericset

// Implement Set[T comparable] as a map[T]struct{}.
type Set[T comparable] map[T]struct{}

func NewSet[T comparable]() Set[T] {
	return make(map[T]struct{})
}

// Add an element to a Set.
func (s Set[T]) Add(elem T) {
	if !s.Contains(elem) {
		s[elem] = struct{}{}
	}
}

// Check if an element is in a Set.
func (s Set[T]) Contains(elem T) bool {
	_, exists := s[elem]

	return exists
}

// Check if two sets have the same elements.
func (s Set[T]) Equals(other Set[T]) bool {
	for key, _ := range s {
		_, exists := other[key]

		if !exists {
			return false
		}
	}

	for key, _ := range other {
		_, exists := s[key]

		if !exists {
			return false
		}
	}

	return true
}
