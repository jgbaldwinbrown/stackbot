package main

func Pop[T any](s *[]T) T {
	i := len(*s) - 1
	t := (*s)[i]
	*s = (*s)[:i]
	return t
}

func Push[T any](s *[]T, t T) {
	*s = append(*s, t)
}

func PushFront[T any](s *[]T, t T) {
	news := make([]T, len(*s)+1)
	copy(news[1:], *s)
	news[0] = t
	*s = news
}

func PopFront[T any](s *[]T) T {
	t := (*s)[0]
	*s = (*s)[1:]
	return t
}

func PushMid[T any](s *[]T, i int, val T) {
	switch i {
	case 0:
		PushFront(s, val)
		return
	case 1:
		Push(s, val)
		return
	default:
	}
	*s = append((*s)[:i+1], (*s)[i:]...)
	(*s)[i] = val
}

func PopMid[T any](s *[]T, i int) T {
	switch i {
	case 0:
		return PopFront(s)
	case len(*s)-1:
		return Pop(s)
	default:
	}
	val := (*s)[i]
	*s = append((*s)[:i], (*s)[i+1:]...)
	return val
}
