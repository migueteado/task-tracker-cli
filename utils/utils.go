package utils

func Max[T any, V int | uint | float64 | string](items []T, field func(T) V) V {
	var max V
	for _, item := range items {
		v := field(item)
		if v > max {
			max = v
		}
	}
	return max
}
