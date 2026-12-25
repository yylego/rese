// Package resb extracts up to nine results and panics if the trailing ok flag is false.
// V checks the ok flag alone. P also rejects nil pointers. C also rejects zero values.
// A map lookup needs two steps. Use v, ok := m[k] and then V1(v, ok).
//
// resb 提取 0 到 9 个结果值，最后的 ok 为 false 时触发 panic。
// V 只检查 ok，P 还要求每个指针非空，C 还要求每个值非零。
// 查映射时，先写 v, ok := m[k]，再调用 V1(v, ok)。
package resb

import (
	"github.com/yylego/rese/internal/resecheck"
)

// V0 checks the ok flag and panics if false
// Use with functions that return just the ok flag
//
// V0 检查布尔标志，如果为 false 则 panic
// 用于返回单个布尔值的函数
func V0(ok bool) {
	resecheck.True(1, ok)
}

// V1 checks the ok flag and returns single value
// Panics if ok is false, otherwise returns the value
//
// V1 检查布尔标志并返回单个值
// 如果布尔值为 false 则 panic，否则返回值
func V1[T1 any](v1 T1, ok bool) T1 {
	resecheck.True(1, ok)
	return v1
}

// V2 checks the ok flag and returns two values
// Panics if ok is false, otherwise returns both values
//
// V2 检查布尔标志并返回两个值
// 如果布尔值为 false 则 panic，否则返回两个值
func V2[T1, T2 any](v1 T1, v2 T2, ok bool) (T1, T2) {
	resecheck.True(1, ok)
	return v1, v2
}

// V3 checks the ok flag and returns three values
// Panics when ok is false and returns the values when true
//
// V3 检查布尔标志并返回三个值
// 当布尔值为 false 时 panic，为 true 时返回值
func V3[T1, T2, T3 any](v1 T1, v2 T2, v3 T3, ok bool) (T1, T2, T3) {
	resecheck.True(1, ok)
	return v1, v2, v3
}

// V4 checks the ok flag and returns 4 values
// Panics when ok is false and returns the values when true
//
// V4 检查布尔标志并返回 4 个值
// 当布尔值为 false 时 panic，为 true 时返回值
func V4[T1, T2, T3, T4 any](v1 T1, v2 T2, v3 T3, v4 T4, ok bool) (T1, T2, T3, T4) {
	resecheck.True(1, ok)
	return v1, v2, v3, v4
}

// V5 checks the ok flag and returns 5 values
// Panics when ok is false and returns the values when true
//
// V5 检查布尔标志并返回 5 个值
// 当布尔值为 false 时 panic，为 true 时返回值
func V5[T1, T2, T3, T4, T5 any](
	v1 T1,
	v2 T2,
	v3 T3,
	v4 T4,
	v5 T5,
	ok bool,
) (T1, T2, T3, T4, T5) {
	resecheck.True(1, ok)
	return v1, v2, v3, v4, v5
}

// V6 checks the ok flag and returns 6 values
// Panics when ok is false and returns the values when true
//
// V6 检查布尔标志并返回 6 个值
// 当布尔值为 false 时 panic，为 true 时返回值
func V6[T1, T2, T3, T4, T5, T6 any](
	v1 T1,
	v2 T2,
	v3 T3,
	v4 T4,
	v5 T5,
	v6 T6,
	ok bool,
) (T1, T2, T3, T4, T5, T6) {
	resecheck.True(1, ok)
	return v1, v2, v3, v4, v5, v6
}

// V7 checks the ok flag and returns 7 values
// Panics when ok is false and returns the values when true
//
// V7 检查布尔标志并返回 7 个值
// 当布尔值为 false 时 panic，为 true 时返回值
func V7[T1, T2, T3, T4, T5, T6, T7 any](
	v1 T1,
	v2 T2,
	v3 T3,
	v4 T4,
	v5 T5,
	v6 T6,
	v7 T7,
	ok bool,
) (T1, T2, T3, T4, T5, T6, T7) {
	resecheck.True(1, ok)
	return v1, v2, v3, v4, v5, v6, v7
}

// V8 checks the ok flag and returns 8 values
// Panics when ok is false and returns the values when true
//
// V8 检查布尔标志并返回 8 个值
// 当布尔值为 false 时 panic，为 true 时返回值
func V8[T1, T2, T3, T4, T5, T6, T7, T8 any](
	v1 T1,
	v2 T2,
	v3 T3,
	v4 T4,
	v5 T5,
	v6 T6,
	v7 T7,
	v8 T8,
	ok bool,
) (T1, T2, T3, T4, T5, T6, T7, T8) {
	resecheck.True(1, ok)
	return v1, v2, v3, v4, v5, v6, v7, v8
}

// V9 checks the ok flag and returns 9 values
// Panics when ok is false and returns the values when true
//
// V9 检查布尔标志并返回 9 个值
// 当布尔值为 false 时 panic，为 true 时返回值
func V9[T1, T2, T3, T4, T5, T6, T7, T8, T9 any](
	v1 T1,
	v2 T2,
	v3 T3,
	v4 T4,
	v5 T5,
	v6 T6,
	v7 T7,
	v8 T8,
	v9 T9,
	ok bool,
) (T1, T2, T3, T4, T5, T6, T7, T8, T9) {
	resecheck.True(1, ok)
	return v1, v2, v3, v4, v5, v6, v7, v8, v9
}

// P0 checks the ok flag and panics if false
// Same as V0 - validates just the ok flag
//
// P0 检查布尔标志，如果为 false 则 panic
// 与 V0 相同 - 验证单个布尔值
func P0(ok bool) {
	resecheck.True(1, ok)
}

// P1 checks the ok flag and pointer non-nil, returns single pointer
// Panics when ok is false and when pointer is nil
//
// P1 检查布尔标志和指针非 nil，返回单个指针
// 当布尔值为 false 时 panic，当指针为 nil 时 panic
func P1[T1 any](v1 *T1, ok bool) *T1 {
	resecheck.True(1, ok)
	resecheck.Full(1, v1)
	return v1
}

// P2 checks the ok flag and pointers non-nil, returns two pointers
// Panics when ok is false and when some pointer is nil
//
// P2 检查布尔标志和指针非 nil，返回两个指针
// 当布尔值为 false 时 panic，当某个指针为 nil 时 panic
func P2[T1, T2 any](v1 *T1, v2 *T2, ok bool) (*T1, *T2) {
	resecheck.True(1, ok)
	resecheck.Full(1, v1)
	resecheck.Full(1, v2)
	return v1, v2
}

// P3 checks the ok flag and pointers non-nil, returns three pointers
// Panics when ok is false and when some pointer is nil
//
// P3 检查布尔标志和指针非 nil，返回三个指针
// 当布尔值为 false 时 panic，当某个指针为 nil 时 panic
func P3[T1, T2, T3 any](v1 *T1, v2 *T2, v3 *T3, ok bool) (*T1, *T2, *T3) {
	resecheck.True(1, ok)
	resecheck.Full(1, v1)
	resecheck.Full(1, v2)
	resecheck.Full(1, v3)
	return v1, v2, v3
}

// P4 checks the ok flag and pointers non-nil, returns 4 pointers
// Panics when ok is false and when some pointer is nil
//
// P4 检查布尔标志和指针非 nil，返回 4 个指针
// 当布尔值为 false 时 panic，当某个指针为 nil 时 panic
func P4[T1, T2, T3, T4 any](v1 *T1, v2 *T2, v3 *T3, v4 *T4, ok bool) (*T1, *T2, *T3, *T4) {
	resecheck.True(1, ok)
	resecheck.Full(1, v1)
	resecheck.Full(1, v2)
	resecheck.Full(1, v3)
	resecheck.Full(1, v4)
	return v1, v2, v3, v4
}

// P5 checks the ok flag and pointers non-nil, returns 5 pointers
// Panics when ok is false and when some pointer is nil
//
// P5 检查布尔标志和指针非 nil，返回 5 个指针
// 当布尔值为 false 时 panic，当某个指针为 nil 时 panic
func P5[T1, T2, T3, T4, T5 any](
	v1 *T1,
	v2 *T2,
	v3 *T3,
	v4 *T4,
	v5 *T5,
	ok bool,
) (*T1, *T2, *T3, *T4, *T5) {
	resecheck.True(1, ok)
	resecheck.Full(1, v1)
	resecheck.Full(1, v2)
	resecheck.Full(1, v3)
	resecheck.Full(1, v4)
	resecheck.Full(1, v5)
	return v1, v2, v3, v4, v5
}

// P6 checks the ok flag and pointers non-nil, returns 6 pointers
// Panics when ok is false and when some pointer is nil
//
// P6 检查布尔标志和指针非 nil，返回 6 个指针
// 当布尔值为 false 时 panic，当某个指针为 nil 时 panic
func P6[T1, T2, T3, T4, T5, T6 any](
	v1 *T1,
	v2 *T2,
	v3 *T3,
	v4 *T4,
	v5 *T5,
	v6 *T6,
	ok bool,
) (*T1, *T2, *T3, *T4, *T5, *T6) {
	resecheck.True(1, ok)
	resecheck.Full(1, v1)
	resecheck.Full(1, v2)
	resecheck.Full(1, v3)
	resecheck.Full(1, v4)
	resecheck.Full(1, v5)
	resecheck.Full(1, v6)
	return v1, v2, v3, v4, v5, v6
}

// P7 checks the ok flag and pointers non-nil, returns 7 pointers
// Panics when ok is false and when some pointer is nil
//
// P7 检查布尔标志和指针非 nil，返回 7 个指针
// 当布尔值为 false 时 panic，当某个指针为 nil 时 panic
func P7[T1, T2, T3, T4, T5, T6, T7 any](
	v1 *T1,
	v2 *T2,
	v3 *T3,
	v4 *T4,
	v5 *T5,
	v6 *T6,
	v7 *T7,
	ok bool,
) (*T1, *T2, *T3, *T4, *T5, *T6, *T7) {
	resecheck.True(1, ok)
	resecheck.Full(1, v1)
	resecheck.Full(1, v2)
	resecheck.Full(1, v3)
	resecheck.Full(1, v4)
	resecheck.Full(1, v5)
	resecheck.Full(1, v6)
	resecheck.Full(1, v7)
	return v1, v2, v3, v4, v5, v6, v7
}

// P8 checks the ok flag and pointers non-nil, returns 8 pointers
// Panics when ok is false and when some pointer is nil
//
// P8 检查布尔标志和指针非 nil，返回 8 个指针
// 当布尔值为 false 时 panic，当某个指针为 nil 时 panic
func P8[T1, T2, T3, T4, T5, T6, T7, T8 any](
	v1 *T1,
	v2 *T2,
	v3 *T3,
	v4 *T4,
	v5 *T5,
	v6 *T6,
	v7 *T7,
	v8 *T8,
	ok bool,
) (*T1, *T2, *T3, *T4, *T5, *T6, *T7, *T8) {
	resecheck.True(1, ok)
	resecheck.Full(1, v1)
	resecheck.Full(1, v2)
	resecheck.Full(1, v3)
	resecheck.Full(1, v4)
	resecheck.Full(1, v5)
	resecheck.Full(1, v6)
	resecheck.Full(1, v7)
	resecheck.Full(1, v8)
	return v1, v2, v3, v4, v5, v6, v7, v8
}

// P9 checks the ok flag and pointers non-nil, returns 9 pointers
// Panics when ok is false and when some pointer is nil
//
// P9 检查布尔标志和指针非 nil，返回 9 个指针
// 当布尔值为 false 时 panic，当某个指针为 nil 时 panic
func P9[T1, T2, T3, T4, T5, T6, T7, T8, T9 any](
	v1 *T1,
	v2 *T2,
	v3 *T3,
	v4 *T4,
	v5 *T5,
	v6 *T6,
	v7 *T7,
	v8 *T8,
	v9 *T9,
	ok bool,
) (*T1, *T2, *T3, *T4, *T5, *T6, *T7, *T8, *T9) {
	resecheck.True(1, ok)
	resecheck.Full(1, v1)
	resecheck.Full(1, v2)
	resecheck.Full(1, v3)
	resecheck.Full(1, v4)
	resecheck.Full(1, v5)
	resecheck.Full(1, v6)
	resecheck.Full(1, v7)
	resecheck.Full(1, v8)
	resecheck.Full(1, v9)
	return v1, v2, v3, v4, v5, v6, v7, v8, v9
}

// C0 checks the ok flag and panics if false
// Same as V0 - validates just the ok flag
//
// C0 检查布尔标志，如果为 false 则 panic
// 与 V0 相同 - 验证单个布尔值
func C0(ok bool) {
	resecheck.True(1, ok)
}

// C1 requires ok to be true and rejects the zero value of T1.
// If T1 is an interface, C1 checks the interface itself.
//
// C1 在 ok 为 false 或结果为 T1 的零值时触发 panic。
// 如果 T1 是接口，C1 检查的是接口自身是否为空。
func C1[T1 comparable](v1 T1, ok bool) T1 {
	resecheck.True(1, ok)
	resecheck.Nice(1, v1)
	return v1
}

// C2 checks the ok flag and values non-zero, returns two comparable values
// Panics when ok is false and when some value is zero
//
// C2 检查布尔标志和值非零，返回两个可比较值
// 当布尔值为 false 时 panic，当某个值为零时 panic
func C2[T1, T2 comparable](v1 T1, v2 T2, ok bool) (T1, T2) {
	resecheck.True(1, ok)
	resecheck.Nice(1, v1)
	resecheck.Nice(1, v2)
	return v1, v2
}

// C3 checks the ok flag and values non-zero, returns three comparable values
// Panics when ok is false and when some value is zero
//
// C3 检查布尔标志和值非零，返回三个可比较值
// 当布尔值为 false 时 panic，当某个值为零时 panic
func C3[T1, T2, T3 comparable](v1 T1, v2 T2, v3 T3, ok bool) (T1, T2, T3) {
	resecheck.True(1, ok)
	resecheck.Nice(1, v1)
	resecheck.Nice(1, v2)
	resecheck.Nice(1, v3)
	return v1, v2, v3
}

// C4 checks the ok flag and values non-zero, returns 4 comparable values
// Panics when ok is false and when some value is zero
//
// C4 检查布尔标志和值非零，返回 4 个可比较值
// 当布尔值为 false 时 panic，当某个值为零时 panic
func C4[T1, T2, T3, T4 comparable](v1 T1, v2 T2, v3 T3, v4 T4, ok bool) (T1, T2, T3, T4) {
	resecheck.True(1, ok)
	resecheck.Nice(1, v1)
	resecheck.Nice(1, v2)
	resecheck.Nice(1, v3)
	resecheck.Nice(1, v4)
	return v1, v2, v3, v4
}

// C5 checks the ok flag and values non-zero, returns 5 comparable values
// Panics when ok is false and when some value is zero
//
// C5 检查布尔标志和值非零，返回 5 个可比较值
// 当布尔值为 false 时 panic，当某个值为零时 panic
func C5[T1, T2, T3, T4, T5 comparable](
	v1 T1,
	v2 T2,
	v3 T3,
	v4 T4,
	v5 T5,
	ok bool,
) (T1, T2, T3, T4, T5) {
	resecheck.True(1, ok)
	resecheck.Nice(1, v1)
	resecheck.Nice(1, v2)
	resecheck.Nice(1, v3)
	resecheck.Nice(1, v4)
	resecheck.Nice(1, v5)
	return v1, v2, v3, v4, v5
}

// C6 checks the ok flag and values non-zero, returns 6 comparable values
// Panics when ok is false and when some value is zero
//
// C6 检查布尔标志和值非零，返回 6 个可比较值
// 当布尔值为 false 时 panic，当某个值为零时 panic
func C6[T1, T2, T3, T4, T5, T6 comparable](
	v1 T1,
	v2 T2,
	v3 T3,
	v4 T4,
	v5 T5,
	v6 T6,
	ok bool,
) (T1, T2, T3, T4, T5, T6) {
	resecheck.True(1, ok)
	resecheck.Nice(1, v1)
	resecheck.Nice(1, v2)
	resecheck.Nice(1, v3)
	resecheck.Nice(1, v4)
	resecheck.Nice(1, v5)
	resecheck.Nice(1, v6)
	return v1, v2, v3, v4, v5, v6
}

// C7 checks the ok flag and values non-zero, returns 7 comparable values
// Panics when ok is false and when some value is zero
//
// C7 检查布尔标志和值非零，返回 7 个可比较值
// 当布尔值为 false 时 panic，当某个值为零时 panic
func C7[T1, T2, T3, T4, T5, T6, T7 comparable](
	v1 T1,
	v2 T2,
	v3 T3,
	v4 T4,
	v5 T5,
	v6 T6,
	v7 T7,
	ok bool,
) (T1, T2, T3, T4, T5, T6, T7) {
	resecheck.True(1, ok)
	resecheck.Nice(1, v1)
	resecheck.Nice(1, v2)
	resecheck.Nice(1, v3)
	resecheck.Nice(1, v4)
	resecheck.Nice(1, v5)
	resecheck.Nice(1, v6)
	resecheck.Nice(1, v7)
	return v1, v2, v3, v4, v5, v6, v7
}

// C8 checks the ok flag and values non-zero, returns 8 comparable values
// Panics when ok is false and when some value is zero
//
// C8 检查布尔标志和值非零，返回 8 个可比较值
// 当布尔值为 false 时 panic，当某个值为零时 panic
func C8[T1, T2, T3, T4, T5, T6, T7, T8 comparable](
	v1 T1,
	v2 T2,
	v3 T3,
	v4 T4,
	v5 T5,
	v6 T6,
	v7 T7,
	v8 T8,
	ok bool,
) (T1, T2, T3, T4, T5, T6, T7, T8) {
	resecheck.True(1, ok)
	resecheck.Nice(1, v1)
	resecheck.Nice(1, v2)
	resecheck.Nice(1, v3)
	resecheck.Nice(1, v4)
	resecheck.Nice(1, v5)
	resecheck.Nice(1, v6)
	resecheck.Nice(1, v7)
	resecheck.Nice(1, v8)
	return v1, v2, v3, v4, v5, v6, v7, v8
}

// C9 checks the ok flag and values non-zero, returns 9 comparable values
// Panics when ok is false and when some value is zero
//
// C9 检查布尔标志和值非零，返回 9 个可比较值
// 当布尔值为 false 时 panic，当某个值为零时 panic
func C9[T1, T2, T3, T4, T5, T6, T7, T8, T9 comparable](
	v1 T1,
	v2 T2,
	v3 T3,
	v4 T4,
	v5 T5,
	v6 T6,
	v7 T7,
	v8 T8,
	v9 T9,
	ok bool,
) (T1, T2, T3, T4, T5, T6, T7, T8, T9) {
	resecheck.True(1, ok)
	resecheck.Nice(1, v1)
	resecheck.Nice(1, v2)
	resecheck.Nice(1, v3)
	resecheck.Nice(1, v4)
	resecheck.Nice(1, v5)
	resecheck.Nice(1, v6)
	resecheck.Nice(1, v7)
	resecheck.Nice(1, v8)
	resecheck.Nice(1, v9)
	return v1, v2, v3, v4, v5, v6, v7, v8, v9
}
