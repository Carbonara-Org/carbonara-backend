package types

import (
	"math/rand"
	"time"

	"golang.org/x/exp/constraints"
)

// Map applies a function to each element in a slice and returns a new slice with the results
func Map[T any, R any](slice []T, fn func(T) R) []R {
	result := make([]R, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// Filter returns a new slice containing only elements that satisfy the predicate
func Filter[T any](slice []T, predicate func(T) bool) []T {
	result := make([]T, 0)
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// Reduce reduces a slice to a single value using an accumulator function
func Reduce[T any, R any](slice []T, initial R, fn func(R, T) R) R {
	result := initial
	for _, v := range slice {
		result = fn(result, v)
	}
	return result
}

// Find returns the first element that satisfies the predicate, or zero value if none found
func Find[T any](slice []T, predicate func(T) bool) (T, bool) {
	for _, v := range slice {
		if predicate(v) {
			return v, true
		}
	}
	var zero T
	return zero, false
}

// FindIndex returns the index of the first element that satisfies the predicate, or -1 if none found
func FindIndex[T any](slice []T, predicate func(T) bool) int {
	for i, v := range slice {
		if predicate(v) {
			return i
		}
	}
	return -1
}

// Contains checks if a slice contains a specific element
func Contains[T comparable](slice []T, element T) bool {
	for _, v := range slice {
		if v == element {
			return true
		}
	}
	return false
}

// ContainsAll checks if a slice contains all elements from another slice
func ContainsAll[T comparable](slice []T, elements []T) bool {
	for _, elem := range elements {
		if !Contains(slice, elem) {
			return false
		}
	}
	return true
}

// ContainsAny checks if a slice contains any element from another slice
func ContainsAny[T comparable](slice []T, elements []T) bool {
	for _, elem := range elements {
		if Contains(slice, elem) {
			return true
		}
	}
	return false
}

// Unique returns a new slice with duplicate elements removed
func Unique[T comparable](slice []T) []T {
	seen := make(map[T]bool, len(slice))
	result := make([]T, 0)

	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}

	return result
}

// Intersection returns a new slice with elements that exist in both slices
func Intersection[T comparable](slice1, slice2 []T) []T {
	set := make(map[T]bool)
	for _, v := range slice1 {
		set[v] = true
	}

	result := make([]T, 0)
	seen := make(map[T]bool)

	for _, v := range slice2 {
		if set[v] && !seen[v] {
			result = append(result, v)
			seen[v] = true
		}
	}

	return result
}

// Union returns a new slice with all unique elements from both slices
func Union[T comparable](slice1, slice2 []T) []T {
	combined := append(append([]T{}, slice1...), slice2...)
	return Unique(combined)
}

// Difference returns elements in slice1 that are not in slice2
func Difference[T comparable](slice1, slice2 []T) []T {
	set := make(map[T]bool)
	for _, v := range slice2 {
		set[v] = true
	}

	result := make([]T, 0)
	for _, v := range slice1 {
		if !set[v] {
			result = append(result, v)
		}
	}

	return result
}

// Chunk splits a slice into chunks of specified size
func Chunk[T any](slice []T, size int) [][]T {
	if size <= 0 {
		return [][]T{}
	}

	var chunks [][]T
	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])
	}

	return chunks
}

// Flatten flattens a slice of slices into a single slice
func Flatten[T any](slices [][]T) []T {
	result := make([]T, 0)
	for _, slice := range slices {
		result = append(result, slice...)
	}
	return result
}

// Reverse returns a new slice with elements in reverse order
func Reverse[T any](slice []T) []T {
	result := make([]T, len(slice))
	for i, v := range slice {
		result[len(slice)-1-i] = v
	}
	return result
}

// Shuffle returns a new slice with elements in random order
func Shuffle[T any](slice []T) []T {
	result := make([]T, len(slice))
	copy(result, slice)

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(result), func(i, j int) {
		result[i], result[j] = result[j], result[i]
	})

	return result
}

// GroupBy groups elements by a key extracted by the key function
func GroupBy[T any, K comparable](slice []T, keyFn func(T) K) map[K][]T {
	result := make(map[K][]T)
	for _, v := range slice {
		key := keyFn(v)
		result[key] = append(result[key], v)
	}
	return result
}

// Partition divides a slice into two slices based on a predicate
func Partition[T any](slice []T, predicate func(T) bool) ([]T, []T) {
	truthy := make([]T, 0)
	falsy := make([]T, 0)

	for _, v := range slice {
		if predicate(v) {
			truthy = append(truthy, v)
		} else {
			falsy = append(falsy, v)
		}
	}

	return truthy, falsy
}

// Sum returns the sum of all elements in a numeric slice
func Sum[T constraints.Integer | constraints.Float](slice []T) T {
	var sum T
	for _, v := range slice {
		sum += v
	}
	return sum
}

// Min returns the minimum value in a slice
func Min[T constraints.Ordered](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}

	min := slice[0]
	for _, v := range slice[1:] {
		if v < min {
			min = v
		}
	}
	return min, true
}

// Max returns the maximum value in a slice
func Max[T constraints.Ordered](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}

	max := slice[0]
	for _, v := range slice[1:] {
		if v > max {
			max = v
		}
	}
	return max, true
}

// Average returns the average of all elements in a numeric slice
func Average[T constraints.Integer | constraints.Float](slice []T) float64 {
	if len(slice) == 0 {
		return 0
	}
	return float64(Sum(slice)) / float64(len(slice))
}

// Pluck extracts a field from each element using an extractor function
func Pluck[T any, R any](slice []T, extractor func(T) R) []R {
	return Map(slice, extractor)
}

// RemoveDuplicates is an alias for Unique
func RemoveDuplicates[T comparable](slice []T) []T {
	return Unique(slice)
}

// Every checks if all elements satisfy the predicate
func Every[T any](slice []T, predicate func(T) bool) bool {
	for _, v := range slice {
		if !predicate(v) {
			return false
		}
	}
	return true
}

// Some checks if at least one element satisfies the predicate
func Some[T any](slice []T, predicate func(T) bool) bool {
	for _, v := range slice {
		if predicate(v) {
			return true
		}
	}
	return false
}

// None checks if no elements satisfy the predicate
func None[T any](slice []T, predicate func(T) bool) bool {
	return !Some(slice, predicate)
}
