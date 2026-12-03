package customset

import (
	"fmt"
	"sort"
	"strings"
)

// Implement Set as a collection of unique string values.
//
// For Set.String, use '{' and '}', output elements as double-quoted strings
// safely escaped with Go syntax, and use a comma and a single space between
// elements. For example, a set with 2 elements, "a" and "b", should be formatted as {"a", "b"}.
// Format the empty set as {}.

// Define the Set type here.
type Set map[string]struct{}

func New() Set {
	return Set{}
}

func NewFromSlice(l []string) Set {
	result := New()

	for _, element := range l {
		result.Add(element)
	}

	return result
}

func (s Set) String() string {
	elements := []string{}

	for element := range s {
		elements = append(elements, element)
	}

	sort.Strings(elements)

	for i, element := range elements {
		elements[i] = fmt.Sprintf("%q", element)
	}

	return "{" + strings.Join(elements, ", ") + "}"
}

func (s Set) IsEmpty() bool {
	return len(s) == 0
}

func (s Set) Has(elem string) bool {
	_, exist := s[elem]
	return exist
}

func (s Set) Add(elem string) {
	s[elem] = struct{}{}
}

func Subset(s1, s2 Set) bool {
	for element := range s1 {
		if !s2.Has(element) {
			return false
		}
	}

	return true
}

func Disjoint(s1, s2 Set) bool {
	for element := range s1 {
		if s2.Has(element) {
			return false
		}
	}

	return true
}

func Equal(s1, s2 Set) bool {
	return len(s1) == len(s2) && Subset(s1, s2)
}

func Intersection(s1, s2 Set) Set {
	result := make(Set)

	for element := range s1 {
		if s2.Has(element) {
			result.Add(element)
		}
	}
	return result
}

func Difference(s1, s2 Set) Set {
	result := make(Set)

	for element := range s1 {
		if !s2.Has(element) {
			result.Add(element)
		}
	}
	return result
}

func Union(s1, s2 Set) Set {
	result := make(Set)

	for element := range s1 {
		result.Add(element)
	}

	for element := range s2 {
		result.Add(element)
	}

	return result
}
