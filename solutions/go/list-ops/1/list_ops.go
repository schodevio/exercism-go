package listops

// IntList is an abstraction of a list of integers which we can define methods on
type IntList []int

func (s IntList) Foldl(fn func(int, int) int, initial int) int {
	acc := initial

    for i := 0; i < len(s); i++ {
        acc = fn(acc, s[i])
    }

    return acc
}

func (s IntList) Foldr(fn func(int, int) int, initial int) int {
	acc := initial

    for i := len(s) - 1; i >= 0; i-- {
        acc = fn(s[i], acc)
    }

    return acc
}

func (s IntList) Filter(fn func(int) bool) IntList {
	out := IntList{}

	for i := 0; i < len(s); i++ {
        if fn(s[i]) {
			out = append(out, s[i])
		}
    }

	return out
}

func (s IntList) Length() int {
	// out := 0

	// for i := 0; i < len(s); i++ {
    //     out++
    // }

	return len(s)
}

func (s IntList) Map(fn func(int) int) IntList {
	out := IntList{}

	for i := 0; i < len(s); i++ {
		out = append(out, fn(s[i]))
    }

	return out
}

func (s IntList) Reverse() IntList {
	out := IntList{}

    for i := len(s) - 1; i >= 0; i-- {
        out = append(out, s[i])
    }
	
    return out
}

func (s IntList) Append(lst IntList) IntList {
	return append(s, lst...)
}

func (s IntList) Concat(lists []IntList) IntList {
	out := IntList{}
	
	for _, list := range lists {
		out = append(out, list...)
	}

	return out
}
