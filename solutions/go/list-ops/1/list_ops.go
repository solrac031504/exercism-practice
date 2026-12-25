package listops

// IntList is an abstraction of a list of integers which we can define methods on
type IntList []int

func (s IntList) Foldl(fn func(int, int) int, initial int) int {
	ret := 0

	if s.Length() == 0 {
		return initial
	}

	for i, val := range s {
		if i == 0 {
			ret = fn(initial, val)
		} else {
			ret = fn(ret, val)
		}
	}

	return ret
}

func (s IntList) Foldr(fn func(int, int) int, initial int) int {
	ret := 0

	if s.Length() == 0 {
		return initial
	}

	for i := len(s) - 1; i >= 0; i-- {
		if i == len(s) - 1 {
			ret = fn(s[i], initial)
		} else {
			ret = fn(s[i], ret)
		}
	}

	return ret
}

func (s IntList) Filter(fn func(int) bool) IntList {
	ret := []int{}

	for _, val := range s {
		if fn(val) {
			ret = append(ret, val)	
		}
	}

	return IntList(ret)
}

func (s IntList) Length() int {
	count := 0
	for range s {
		count++
	}
	return count
}

func (s IntList) Map(fn func(int) int) IntList {
	ret := []int{}

	for _, val := range s {
		ret = append(ret, fn(val))
	}

	return ret
}

func (s IntList) Reverse() IntList {
	ret := []int{}
	for i := len(s) - 1; i >= 0; i-- {
		ret = append(ret, s[i])
	}

	return IntList(ret)
}

func (s IntList) Append(lst IntList) IntList {
	for _, val := range lst {
		s = IntList(append(s, val))
	}

	return s
}

func (s IntList) Concat(lists []IntList) IntList {
	ret := []int{}

	for _, lst := range lists {
		for _, val := range lst {
			ret = append(ret, val)
		}
	}
	return IntList(ret)
}
