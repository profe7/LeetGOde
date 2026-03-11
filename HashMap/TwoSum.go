package main

func twoSum(nums []int, target int) []int {
	//Problem statement
	//We are given an array of integer nums and integer target. The problem asks us to return the indices of two numbers such that
	//When those two numbers are added up together, they form the target. We may assume that each input would have exactly one solution, and we may not use the same element twice.
	//We can return the answer in any order.

	//Approach
	//Rather than flailing around with two pointers, where for every element we have to check it's addition result with every other element
	//We can just use the map data structure, where each element corresponds to an index
	//Utilizing this map, for each element we check if there exists it's complement that form the target inside the map
	//If it exists, get the index value by accessing the map, and return the current index we are checking
	//If it doesn't just put the number in the map with it's index, it will be of use to us in the future

	//Time complexity
	//The time complexity of this approach is O(n) + O(1) because at the worst case we iterate through all the elements, and accessing the map costs constant time

	//Space complexity
	//The space compelxity of this approach is O(n) because at the worst case we will be saving all of the elements into the map

	//Data structure
	//As mentioned before we will be using a map data structure for this approach

	//Code
	m := make(map[int]int)
	for i, v := range nums {
		c := target - v
		idx, seen := m[c]
		if seen {
			return []int{idx, i}
		}
		m[v] = i
	}
	return nil
}
