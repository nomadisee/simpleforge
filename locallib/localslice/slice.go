package localslice

func Slice[T any](slice ...T) []T {
	return slice
}

func Has[T comparable](slice []T, item T) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func ContainsAll[T comparable](slice []T, items []T) bool {
	existing := make(map[T]bool)
	for _, item := range slice {
		existing[item] = true
	}
	for _, item := range items {
		if _, ok := existing[item]; !ok {
			return false
		}
	}

	return true
}

func Missing[T comparable](slice []T, items []T) []T {
	existing := make(map[T]bool)
	for _, item := range slice {
		existing[item] = true
	}
	missing := make([]T, 0, len(items))
	for _, item := range items {
		if _, ok := existing[item]; !ok {
			missing = append(missing, item)
		}
	}

	return missing
}

func AssertEqual[T comparable](slice1, slice2 []T) bool {
	if len(slice1) != len(slice2) {
		return false
	}
	for i, item := range slice1 {
		if item != slice2[i] {
			return false
		}
	}
	return true
}

func Filter[T any](slice []T, fn func(T) bool) []T {
	result := make([]T, 0, len(slice))
	for _, item := range slice {
		if fn(item) {
			result = append(result, item)
		}
	}
	return result
}

func Map[I, O any](slice []I, fn func(I) O) []O {
	result := make([]O, 0, len(slice))
	for _, item := range slice {
		result = append(result, fn(item))
	}
	return result
}

func Deduplicate[T comparable](slice []T) []T {
	keys := make(map[T]bool)
	list := []T{}
	for _, entry := range slice {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}

func HasDuplicate[T comparable](slice []T) bool {
	keys := make(map[T]bool)
	for _, entry := range slice {
		if _, value := keys[entry]; value {
			return true
		}
		keys[entry] = true
	}
	return false
}

func Flatten[T any](slices [][]T) []T {
	result := make([]T, 0, len(slices))
	for _, slice := range slices {
		result = append(result, slice...)
	}
	return result
}

func Intersect[T comparable](slice1 []T, slice2 []T) []T {
	m := make(map[T]bool)
	for _, item := range slice2 {
		m[item] = true
	}
	list := []T{}
	for _, item := range slice1 {
		if _, value := m[item]; value {
			list = append(list, item)
		}
	}
	return list
}

func IntSeq1N(n uint) []int {
	ns := make([]int, n)
	for i := range ns {
		ns[i] = i + 1
	}
	return ns
}
