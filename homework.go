package homework01

import (
	"container/list"
	"sort"
	"strconv"
)

// 1. 只出现一次的数字
// 给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。
func SingleNumber(nums []int) int {
	elements := make(map[int]int)
	for _, num := range nums {
		value, ok := elements[num]
		if ok {
			elements[num] = value + 1
		} else {
			elements[num] = 1
		}
	}
	for key, value := range elements {
		if value == 1 {
			return key
		}
	}
	panic("没有找到出现一次的元素")
}

// 2. 回文数
// 判断一个整数是否是回文数
func IsPalindrome(x int) bool {
	if x < 0 {
		return false
	}

	str := strconv.Itoa(x)
	len := len(str)
	flag := true
	for i := 0; i < len; i++ {
		if str[i] != str[len-i-1] {
			flag = false
			break
		}
	}
	return flag
}

// 3. 有效的括号
// 给定一个只包括 '(', ')', '{', '}', '[', ']' 的字符串，判断字符串是否有效
func IsValid(s string) bool {
	bracketsMap := map[byte]byte{'{': '}', '[': ']', '(': ')'}
	stack := list.New()
	lens := len(s)
	for i := 0; i < lens; i++ {
		element := s[i]
		//取栈顶的元素与当前元素匹配，则弹出，否则压入
		if stack.Len() > 0 {
			top := stack.Back().Value.(byte)
			r, ok := bracketsMap[top]
			if ok && r == element {
				stack.Remove(stack.Back())
				continue
			}
		}
		stack.PushBack(element)
	}
	return stack.Len() == 0
}

// 4. 最长公共前缀
// 查找字符串数组中的最长公共前缀
func LongestCommonPrefix(strs []string) string {
	pos := 0
	str := strs[0]
	for i := 0; i < len(str); i++ {
		s := str[i]
		endFlag := false
		for _, v := range strs {
			if i == len(v) || s != v[i] {
				endFlag = true
				break
			}
		}
		if endFlag {
			break
		}
		pos++
	}

	if pos == 0 {
		return ""
	}
	return str[0:pos]
}

// 5. 加一
// 给定一个由整数组成的非空数组所表示的非负整数，在该数的基础上加一
func PlusOne(digits []int) []int {
	len := len(digits)
	pos := len - 1
	for {
		value := digits[pos] + 1
		if value != 10 {
			digits[pos] = value
			break
		}
		digits[pos] = 0
		pos--
		if pos < 0 {
			if digits[0] == 0 {
				return append([]int{1}, digits...)
			}
			break
		}
	}
	return digits
}

// 6. 删除有序数组中的重复项
// 给你一个有序数组 nums ，请你原地删除重复出现的元素，使每个元素只出现一次，返回删除后数组的新长度。
// 不要使用额外的数组空间，你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。
func RemoveDuplicates(nums []int) int {
	i := 0
	for j := i + 1; j < len(nums); j++ {
		if nums[i] != nums[j] {
			nums[i+1] = nums[j]
			i++
		}
	}
	return i + 1
}

// 7. 合并区间
// 以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
// 请你合并所有重叠的区间，并返回一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间。
func Merge(intervals [][]int) [][]int {

	// 先对原始数组按起始位置排序
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	lens := len(intervals)
	var result [][]int
	//第一个区间先添加进去
	result = append(result, intervals[0])
	for i := 1; i < lens; i++ {
		interval := intervals[i]
		inner := result[len(result)-1]
		// 存在重叠
		if interval[0] <= inner[1] {
			if inner[1] < interval[1] {
				inner[1] = interval[1]
			}
		} else {
			result = append(result, interval)
		}

	}
	return result
}

// 8. 两数之和
// 给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数
func TwoSum(nums []int, target int) []int {
	m := make(map[int]int, len(nums))
	for index, value := range nums {
		m[value] = index
	}

	for i := 0; i < len(nums); i++ {
		x := nums[i]
		y := target - x
		value, ok := m[y]
		if ok && i != value {
			return []int{i, value}
		}
	}
	return nil
}
