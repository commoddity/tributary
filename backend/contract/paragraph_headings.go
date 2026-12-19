package contract

// FilterHeadingStarts keeps heading offsets that are also paragraph starts.
func FilterHeadingStarts(paragraphStarts, headingStarts []int) []int {
	if len(paragraphStarts) == 0 || len(headingStarts) == 0 {
		return nil
	}
	inStarts := make(map[int]bool, len(paragraphStarts))
	for _, n := range paragraphStarts {
		inStarts[n] = true
	}
	var out []int
	for _, n := range headingStarts {
		if inStarts[n] {
			out = append(out, n)
		}
	}
	return out
}
