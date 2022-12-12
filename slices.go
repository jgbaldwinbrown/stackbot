package main

import (
	"sort"
	"fmt"
)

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

func GetMids[T any](s []T, idxs []int) ([]T, error) {
	out := make([]T, len(idxs))
	for i, idx := range idxs {
		if idx < 0 || idx >= len(s) {
			return nil, fmt.Errorf("GetMids: idx %v is outside of slice with len %v", idx, len(s))
		}
		out[i] = s[idx]
	}
	return out, nil
}

func HasDups[T comparable](sl []T) bool {
	accum := map[T]struct{}{}
	for _, t := range sl {
		if _, ok := accum[t]; ok {
			return true
		}
		accum[t] = struct{}{}
	}
	return false
}

func RemoveDups[T comparable](sl []T) []T {
	accum := map[T]struct{}{}
	var out []T

	for _, t := range sl {
		if _, ok := accum[t]; !ok {
			out = append(out, t)
		}
		accum[t] = struct{}{}
	}
	return out
}

func PopMids[T any](s *[]T, idxs []int) ([]T, error) {
	out, err := GetMids(*s, idxs)
	if err != nil {
		return nil, err
	}

	nodups := RemoveDups(idxs)

	sort.Slice(nodups, func(i, j int) bool {return nodups[j] < nodups[i]})
	for _, idx := range nodups {
		if idx < 0 || idx >= len(*s) {
			return nil, fmt.Errorf("PopMids: idx %v is outside of slice with len %v", idx, len(*s))
		}
		PopMid(s, int(idx))
	}
	return out, nil
}
