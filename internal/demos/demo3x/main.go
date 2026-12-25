package main

import (
	"fmt"

	"github.com/yylego/rese"
	"github.com/yylego/rese/resb"
)

// lookupValue simulates a map lookup operation
// Returns the value and an ok flag indicating presence
//
// lookupValue 模拟映射查找操作
// 返回值和布尔标志表示成功与否
func lookupValue(key string) (string, bool) {
	data := map[string]string{
		"name": "Alice",
		"team": "Platform",
		"role": "Engineer",
	}
	value, ok := data[key]
	return value, ok
}

// lookupNumber simulates retrieving a numeric value
// Returns a numeric value and an ok flag indicating presence
//
// lookupNumber 模拟获取数字值
// 返回数字和布尔标志表示是否存在
func lookupNumber(key string) (int, bool) {
	data := map[string]int{
		"age":   30,
		"score": 95,
		"count": 100,
	}
	value, ok := data[key]
	return value, ok
}

// Account represents a simple account data structure
// Account 表示简单的账号数据结构
type Account struct {
	Name string
}

// lookupAccount simulates finding an account using its ID
// Returns an Account pointer and an ok flag indicating presence
//
// lookupAccount 模拟根据 ID 查找账号
// 返回账号指针和布尔标志表示是否存在
func lookupAccount(id int) (*Account, bool) {
	accounts := map[int]*Account{
		1: {
			Name: "Bob",
		},
	}
	account, ok := accounts[id]
	return account, ok
}

// getItems demonstrates slice return with error
// Shows A1 checking that the slice has elements
//
// getItems 演示返回切片及错误
// 展示 A1 用于切片验证
func getItems() ([]string, error) {
	return []string{"apple", "banana", "orange"}, nil
}

// getScores demonstrates map return with error
// Shows M1 checking that the map has entries
//
// getScores 演示返回映射及错误
// 展示 M1 用于映射验证
func getScores() (map[string]int, error) {
	return map[string]int{"math": 95, "english": 88}, nil
}

func main() {
	// Example 1: resb.V1 usage - checks the ok flag and returns the value
	// Panics when ok is false
	//
	// 示例 1: resb.V1 用法 - 检查布尔值并返回值
	// 当布尔值为 false 时 panic
	name := resb.V1(lookupValue("name"))
	fmt.Println("Name:", name)

	// Example 2: resb.V1 with numeric type
	// Demonstrates resb works with different data types
	//
	// 示例 2: resb.V1 处理数字类型
	// 演示 resb 可以处理不同数据类型
	age := resb.V1(lookupNumber("age"))
	fmt.Println("Age:", age)

	// Example 3: resb.P1 usage - checks the ok flag and the pointer
	// Panics when ok is false and when pointer is nil
	//
	// 示例 3: resb.P1 用法 - 检查布尔值和指针
	// 当布尔值为 false 时 panic，当指针为 nil 时 panic
	account := resb.P1(lookupAccount(1))
	fmt.Println("Account:", account.Name)

	// Example 4: A1 usage - validates slice has elements
	// Panics when error is present and when slice is nil/has no elements
	//
	// 示例 4: A1 用法 - 验证切片有元素
	// 当有错误时 panic，当切片为 nil/无元素时 panic
	items := rese.A1(getItems())
	fmt.Println("Items:", items)

	// Example 5: M1 usage - validates map has entries
	// Panics when error is present and when map is nil/has no entries
	//
	// 示例 5: M1 用法 - 验证映射有条目
	// 当有错误时 panic，当映射为 nil/无条目时 panic
	scores := rese.M1(getScores())
	fmt.Println("Scores:", scores)

	// Example 6: Compact inline usage with resb
	// Demonstrates clean map lookup without intermediate variables
	//
	// 示例 6: 使用 resb 的简洁内联用法
	// 演示不使用中间变量的简洁映射查找
	message := fmt.Sprintf(
		"%s in team %s works as %s",
		resb.V1(lookupValue("name")),
		resb.V1(lookupValue("team")),
		resb.V1(lookupValue("role")),
	)
	fmt.Println(message)
}
