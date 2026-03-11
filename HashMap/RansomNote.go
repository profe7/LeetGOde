package main

func canConstruct(ransomNote string, magazine string) bool {
	//Problem statement
	//We are given two strings ransomNote and magazine
	//We are asked to return the possibility of forming the ransom note string with letters in the magazine
	//We return true if possible and false otherwise
	//Each letter in the magazine can only be used once in the ransomNote

	//Approach
	//We can approach this problem by using a map that acts as a frequency map
	//First we build the map with the letters in the magazine
	//And for each letter in the ransomNote, we decrease the frequency in the map, signifying a used letter
	//If at any point we encounter a character in the ransomNote that does not exist or the frequency is already depleted to 0
	//Then we return false
	//If we finish iterating the ransomNote string, we return true, it's possible to form the ransom note with the letters in the magazine

	//Time complexity
	//This approach costs us linear time both for populating the frequency map and checking the ransomNote validity

	//Space complexity
	//This approach costs us linear space, at the worst case all the characters in the magazine are unique, leading us to store all of them in the map

	//Code
	m := make(map[rune]int)

	for _, c := range magazine {
		m[c]++
	}

	for _, r := range ransomNote {
		v, k := m[r]
		if !k || v == 0 {
			return false
		}
		m[r]--
	}

	return true
}
