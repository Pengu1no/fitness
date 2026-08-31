package util

type Optional[T any] struct {
	Value     T
	IsPresent bool
}

func (o Optional[T]) GetOrFallback(fallback T) T {
	if !o.IsPresent {
		return fallback
	}
	return o.Value
}
