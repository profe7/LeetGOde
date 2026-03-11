package main

import (
	"sort"
)

func groupAnagrams(strs []string) [][]string {
	//Problem statement
	//We are given an array of strings, an anagram is basically a rearranged version of a particular string
	//For example, nivil is an anagram of livin
	//The problem asks us to group words that form the same anagram

	//Approach
	//We can utilize a map for this problem, each key holds an array of words that fit into that family of anagram
	//The question then becomes what key should we use that we can identify where each word should go in the group?
	//Since an anagram is basically rearangging characters to form another word from the original
	//The simplest way to identify which group a word should go into is by sorting it
	//eat and tea for example, if sorted will form the same word, we can use that as a key to group them together since they form the same thing
	//This way we only have to scan once without going back and forth, a linear time and linear space solution

	//Time complexity
	//As mentioned before since we only scan the array once, this is a linear solution O(n)

	//Space complexity
	//The space complexity is also linear, because at the worst case we will store every sorted form of the word as keys in the map

	//Data structure
	//This solution will use a map as it's main data structure

	//Code

	m := make(map[string][]string)
	var r [][]string

	for _, s := range strs {
		chs := []rune(s)
		sort.Slice(chs, func(i, j int) bool {
			return chs[i] < chs[j]
		})
		k := string(chs)
		m[k] = append(m[k], s)
	}

	for _, g := range m {
		r = append(r, g)
	}

	return r
}
