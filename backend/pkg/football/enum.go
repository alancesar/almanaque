package football

// invert returns the reverse of m, mapping each value back to its key. The
// values of m must be unique, otherwise the surviving key is arbitrary.
func invert[K, V comparable](m map[K]V) map[V]K {
	inverted := make(map[V]K, len(m))
	for k, v := range m {
		inverted[v] = k
	}

	return inverted
}
