package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// SingleNumber1 1. 只出现一次的数字
// 给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。
func SingleNumber1(nums []int) (int, error) {
	if len(nums) == 0 {
		return 0, errors.New("数组不能为空")
	}
	//保存 出现次数
	valueMap := make(map[int]int)
	for _, value := range nums {
		_, exists := valueMap[value]
		if !exists {
			valueMap[value] = 1
		} else {
			oldValue := valueMap[value]
			valueMap[value] = oldValue + 1
		}
	}
	var value int
	for k, v := range valueMap {
		if v == 1 {
			value = k
			break
		}
	}
	return value, nil
}

// SingleNumber2 1. 只出现一次的数字
// 给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。
func SingleNumber2(nums []int) (int, error) {
	if len(nums) == 0 {
		return 0, errors.New("数组不能为空")
	}
	//保存唯一数字  -只有出现两次可以 三次以上这个无法实现
	unique := make(map[int]int)
	for _, value := range nums {
		//如果存在判断唯一里面是否有 有的话删除
		_, uniqueExists := unique[value]
		if uniqueExists {
			delete(unique, value)
		} else {
			unique[value] = value
		}
	}
	var value int
	for _, v := range unique {
		value = v
		break //
	}
	return value, nil
}

// IsPalindrome 2. 回文数
// 判断一个整数是否是回文数
func IsPalindrome(x int) bool {
	//把int变成 int[]
	str := fmt.Sprintf("%d", x) // 123 → "123"
	var intArray []int
	for i := 0; i < len(str); i++ {
		s := str[i : i+1]
		// 转成数字
		num, _ := strconv.Atoi(s)
		intArray = append(intArray, num)
	}
	if len(intArray) == 0 {
		return false
	}

	for i := 0; i < len(intArray)/2; i++ {
		a := intArray[i]
		b := intArray[len(intArray)-1-i]
		if a != b {
			return false
		}
	}
	return true
}

// IsValid 3. 有效的括号
// 给定一个只包括 '(', ')', '{', '}', '[', ']' 的字符串，判断字符串是否有效
func IsValid(s string) bool {

	if len(s)%2 == 1 {
		return false
	}
	olds := s
	for i := 0; i < len(s)/2+1; i++ {
		if strings.Contains(olds, "()") {
			olds = strings.ReplaceAll(olds, "()", "")
		}
		if strings.Contains(olds, "{}") {
			olds = strings.ReplaceAll(olds, "{}", "")
		}
		if strings.Contains(olds, "[]") {
			olds = strings.ReplaceAll(olds, "[]", "")
		}
	}
	if len(olds) == 0 {
		return true
	}

	return false
}

// LongestCommonPrefix 4. 最长公共前缀
// 查找字符串数组中的最长公共前缀
func LongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	//找到最短 做循环次数
	short := len(strs[0])
	s := strs[0]
	for i := 0; i < len(strs); i++ {
		if len(strs[i]) < short {
			short = len(strs[i])
			s = strs[i]
		}
	}
	str := ""
	flag := false
	for i := 0; i < short; i++ {
		currentChar := s[i : i+1]
		for j := 0; j < len(strs); j++ {
			if strs[j][i:i+1] != currentChar {
				flag = true
				break
			}
		}
		if flag {
			break
		}
		str += currentChar
	}

	return str
}

// PlusOne 5. 加一
// 给定一个由整数组成的非空数组所表示的非负整数，在该数的基础上加一
func PlusOne(digits []int) []int {
	for i := len(digits) - 1; i >= 0; i-- {
		num := digits[i] + 1
		if num != 10 {
			digits[i] = num
			return digits
		}
		digits[i] = 0
	}
	return append([]int{1}, digits...)
}

// RemoveDuplicates 6. 删除有序数组中的重复项
// 给你一个有序数组 nums ，请你原地删除重复出现的元素，使每个元素只出现一次，返回删除后数组的新长度。
// 不要使用额外的数组空间，你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。
func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	i := 0
	for j := 1; j < len(nums); j++ {
		if nums[i] != nums[j] {
			i++
			nums[i] = nums[j]
		}
	}
	return i + 1
}

// Merge 7. 合并区间
// 以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
// 请你合并所有重叠的区间，并返回一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间。
func Merge(intervals [][]int) [][]int {
	// TODO: implement
	return nil
}

// TwoSum 8. 两数之和
// 给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数
func TwoSum(nums []int, target int) []int {
	if len(nums) == 0 {
		return nil
	}
	var back []int
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				back = []int{i, j}
				return back
			}
		}
	}
	return nil
}
