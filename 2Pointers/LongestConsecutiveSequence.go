package main


func longestConsecutive(nums []int) int {
	s := make(map[int]struct{})
	r := 0
	for _, n := range nums {
		s[n] = struct{}{}
	}

	for n := range s {
		_, ex := s[n-1]
		if !ex {
			c := n
			l := 1
			for {
				if _, ok := s[c+1]; !ok {
					break
				}
				c++
				l++
			}
			if l > r {
				r = l
			}
		}
	}

	return r
}