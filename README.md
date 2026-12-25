<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/rese/release.yml?branch=main&label=BUILD)](https://github.com/yylego/rese/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/rese)](https://pkg.go.dev/github.com/yylego/rese)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/rese/main.svg)](https://coveralls.io/github/yylego/rese?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.22%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/rese.svg)](https://github.com/yylego/rese/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/rese)](https://goreportcard.com/report/github.com/yylego/rese)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# rese

**rese** = **res** (result) + **e** (error) - Streamline Go error handling with elegant result extraction.

Use rese when a failed check should cause a panic. If the calling code can handle the failure, return the error instead.

## Design Intent

**Explicit checks** (with the functions from [Example 1](internal/demos/demo1x/main.go)):

```go
text, err := getValue()
if err != nil {
	panic(err)
}

num, err := getNumber()
if err != nil {
	panic(err)
}

fmt.Printf("%s: %d\n", text, num)
```

**With rese:**

```go
fmt.Printf("%s: %d\n", rese.V1(getValue()), rese.V1(getNumber()))
```

Both snippets check the results in the same sequence. On failure, rese logs the cause and panics with it.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

---

## Installation

```bash
go get github.com/yylego/rese
```

---

## Quick Start

The snippets use functions from [Example 1](internal/demos/demo1x/main.go) and [Example 2](internal/demos/demo2x/main.go).

### Basic Value Handling

```go
// V checks the error alone, so zero values pass.
value := rese.V1(getValue())
text, count := rese.V2(getTwoValues())
```

### Pointer Validation

```go
// P1 checks the error first, then rejects a nil account.
account := rese.P1(getAccount())
```

### Non-Zero Value Validation

```go
// C1 checks the error first, then rejects zero.
number := rese.C1(getNumber())
```

---

## Function Series Overview

Each series checks the error first. The digit counts the result values (0–9), excluding the error. F and R take a function and invoke it once.

| Series              | Purpose                          | Example Usage           |
| ------------------- | -------------------------------- | ----------------------- |
| **V** (Value)       | Check error, return value(s)     | `rese.V1(getValue())`   |
| **P** (Pointer)     | Check error + pointer non-nil    | `rese.P1(getAccount())` |
| **C** (Comparable)  | Check error + value non-zero     | `rese.C1(getNumber())`  |
| **A** (Slice)       | Check error + slice has elements | `rese.A1(getItems())`   |
| **M** (Map)         | Check error + map has entries    | `rese.M1(getScores())`  |
| **F** (Function)    | Execute function + V series      | `rese.F1(getValue)`     |
| **R** (Run pointer) | Execute function + P series      | `rese.R1(getAccount)`   |

### resb Subpackage (Boolean Results)

The lookup functions in [Example 3](internal/demos/demo3x/main.go) return a trailing `ok` flag. A false flag triggers a panic before resb checks the values.

| Series     | Purpose                    | Example Usage                  |
| ---------- | -------------------------- | ------------------------------ |
| **resb.V** | Check ok, return value(s)  | `resb.V1(lookupValue("name"))` |
| **resb.P** | Check ok + pointer non-nil | `resb.P1(lookupAccount(1))`    |
| **resb.C** | Check ok + value non-zero  | `resb.C1(lookupNumber("age"))` |

### Panic Outcome

When a check fails, rese writes a PANIC log, then panics with an `error`. Given an error, it panics with that same error, so once you assert that the value from `recover()` is an `error`, `errors.Is` and `errors.As` work on it.

The log points at the line that calls rese. With `defer`, it points at the line where the enclosing function exits; if that function is panicking at that moment, it points inside the Go runtime, and the stack trace in the log shows the function.

---

## Usage

### Example 1: Value Series (V)

```go
package main

import (
	"fmt"

	"github.com/yylego/rese"
)

// getValue simulates a function returning a value and an error
// Demonstrates error handling with V1 function
func getValue() (string, error) {
	return "success-result", nil
}

// getNumber simulates a function returning an int and an error
// Used to demonstrate V1 with different data types
func getNumber() (int, error) {
	return 42, nil
}

// getTwoValues demonstrates returning two values and an error
// Shows V2 extracting both values
func getTwoValues() (string, int, error) {
	return "data", 100, nil
}

func main() {
	// Example 1: Basic V1 usage - extracts value when no error
	// When error is present, V1 panics
	result := rese.V1(getValue())
	fmt.Println("Result:", result)

	// Example 2: V1 with numeric type
	// Demonstrates V1 works with different data types
	number := rese.V1(getNumber())
	fmt.Println("Number:", number)

	// Example 3: V2 usage - extracts two values when no error
	// Shows handling of multiple return values
	text, count := rese.V2(getTwoValues())
	fmt.Println("Text:", text, "Count:", count)

	// Example 4: Compact inline usage
	// Demonstrates clean code without intermediate variables
	message := fmt.Sprintf("Got %s with count %d", rese.V1(getValue()), rese.V1(getNumber()))
	fmt.Println(message)
}
```

⬆️ **Source:** [Source](internal/demos/demo1x/main.go)

### Example 2: Pointer Series (P)

```go
package main

import (
	"fmt"

	"github.com/yylego/rese"
)

// Account represents a simple account data structure
// Used to demonstrate pointer validation with P1
type Account struct {
	Name string
	Age  int
}

// getAccount simulates fetching account data
// Returns an Account pointer alongside an error
func getAccount() (*Account, error) {
	return &Account{
		Name: "Alice",
		Age:  30,
	}, nil
}

// Config represents application configuration
// Used to demonstrate P series with different types
type Config struct {
	Host string
	Port int
}

// getConfig simulates fetching configuration
// Returns a Config pointer alongside an error
func getConfig() (*Config, error) {
	return &Config{
		Host: "localhost",
		Port: 8080,
	}, nil
}

// getTwoPointers demonstrates returning two pointers and an error
// Shows P2 validating both pointers
func getTwoPointers() (*Account, *Config, error) {
	account := &Account{
		Name: "Bob",
		Age:  25,
	}
	config := &Config{
		Host: "0.0.0.0",
		Port: 9090,
	}
	return account, config, nil
}

func main() {
	// Example 1: Basic P1 usage - validates pointer is non-nil
	// Panics when error is present and when pointer is nil
	account := rese.P1(getAccount())
	fmt.Printf("Account: %s, Age: %d\n", account.Name, account.Age)

	// Example 2: P1 with different type
	// Demonstrates P1 works with various pointer types
	config := rese.P1(getConfig())
	fmt.Printf("Config: %s:%d\n", config.Host, config.Port)

	// Example 3: P2 usage - validates two pointers
	// Shows handling of multiple pointer return values
	acc, cfg := rese.P2(getTwoPointers())
	fmt.Printf("Account: %s, Config: %s:%d\n", acc.Name, cfg.Host, cfg.Port)

	// Example 4: Read both fields from the same account
	// Reuse the result of P1 to avoid a second lookup
	message := fmt.Sprintf("Account %s is %d years old", account.Name, account.Age)
	fmt.Println(message)
}
```

⬆️ **Source:** [Source](internal/demos/demo2x/main.go)

### Example 3: Multiple Series (resb, A, M)

```go
package main

import (
	"fmt"

	"github.com/yylego/rese"
	"github.com/yylego/rese/resb"
)

// lookupValue simulates a map lookup operation
// Returns the value and an ok flag indicating presence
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
type Account struct {
	Name string
}

// lookupAccount simulates finding an account using its ID
// Returns an Account pointer and an ok flag indicating presence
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
func getItems() ([]string, error) {
	return []string{"apple", "banana", "orange"}, nil
}

// getScores demonstrates map return with error
// Shows M1 checking that the map has entries
func getScores() (map[string]int, error) {
	return map[string]int{"math": 95, "english": 88}, nil
}

func main() {
	// Example 1: resb.V1 usage - checks the ok flag and returns the value
	// Panics when ok is false
	name := resb.V1(lookupValue("name"))
	fmt.Println("Name:", name)

	// Example 2: resb.V1 with numeric type
	// Demonstrates resb works with different data types
	age := resb.V1(lookupNumber("age"))
	fmt.Println("Age:", age)

	// Example 3: resb.P1 usage - checks the ok flag and the pointer
	// Panics when ok is false and when pointer is nil
	account := resb.P1(lookupAccount(1))
	fmt.Println("Account:", account.Name)

	// Example 4: A1 usage - validates slice has elements
	// Panics when error is present and when slice is nil/has no elements
	items := rese.A1(getItems())
	fmt.Println("Items:", items)

	// Example 5: M1 usage - validates map has entries
	// Panics when error is present and when map is nil/has no entries
	scores := rese.M1(getScores())
	fmt.Println("Scores:", scores)

	// Example 6: Compact inline usage with resb
	// Demonstrates clean map lookup without intermediate variables
	message := fmt.Sprintf(
		"%s in team %s works as %s",
		resb.V1(lookupValue("name")),
		resb.V1(lookupValue("team")),
		resb.V1(lookupValue("role")),
	)
	fmt.Println(message)
}
```

⬆️ **Source:** [Source](internal/demos/demo3x/main.go)

---

## Examples

These snippets use the functions in the examples above. The standard packages used below are `fmt`, `net`, `os` and `strconv`.

### C Series - Comparable Value Validation

`rese.C1` and `resb.C1` compare against the zero value of the argument type. An interface holding `int(0)` is non-nil. Pass the concrete `int` to reject zero.

**Check a non-zero int value:**

```go
id := rese.C1(strconv.Atoi("12345"))
fmt.Println("ID:", id)
```

**Validate multiple comparable values:**

```go
host, port := rese.C2(net.SplitHostPort("localhost:8080"))
fmt.Println(host, port) // Both strings must have content.
```

### A Series - Slice Validation

**Ensure slice has elements:**

```go
items := rese.A1(getItems())  // Returns []string{"apple", "banana", "orange"}
fmt.Println("Items:", items)
```

The result has the same type as the input. Given a `json.RawMessage`, `A1` returns a `json.RawMessage` that can be passed straight to `json.Marshal`.

### M Series - Map Validation

**Ensure map has entries:**

```go
scores := rese.M1(getScores())  // Returns map[string]int{"math": 95, "english": 88}
fmt.Println("Scores:", scores)
```

The result has the same type as the input. Given an `http.Header`, `M1` returns an `http.Header`, so methods such as `Get` can be used at once.

### F Series - Function Execution

**Pass a function without calling it:**

```go
data := rese.F1(getValue)
fmt.Println(data) // success-result
```

**Execute with multiple returns:**

```go
text, count := rese.F2(getTwoValues) // F2 checks the error and accepts zero values.
fmt.Println(text, count)
```

### Boolean Result Handling (resb)

**Handle map lookup results:**

```go
value := resb.V1(lookupValue("name")) // Alice
fmt.Println("Value:", value)
```

**Read an environment variable that must be set:**

```go
home := resb.V1(os.LookupEnv("HOME")) // V1 accepts "" when HOME is set.
fmt.Println(home)
```

---

## Complete Function Reference

### V Series - Value Validation

| Function                                           | Description                    |
| -------------------------------------------------- | ------------------------------ |
| `V1[T1 any](v1 T1, err error) T1`                  | Check error, return 1 value    |
| `V2[T1, T2 any](v1 T1, v2 T2, err error) (T1, T2)` | Check error, return 2 values   |
| `V3` ~ `V9`                                        | Check error, return 3-9 values |

> **Note:** `V0(err error)` has no value to return; use [must](https://github.com/yylego/must) to check such an error.

### P Series - Pointer Validation

| Function                                               | Description                                         |
| ------------------------------------------------------ | --------------------------------------------------- |
| `P1[T1 any](v1 *T1, err error) *T1`                    | Check error + pointer non-nil, return 1 pointer     |
| `P2[T1, T2 any](v1 *T1, v2 *T2, err error) (*T1, *T2)` | Check error + pointers non-nil, return 2 pointers   |
| `P3` ~ `P9`                                            | Check error + pointers non-nil, return 3-9 pointers |

> **Note:** `P0` performs the same error check as `V0`; use [must](https://github.com/yylego/must) when no pointers need validation.

### C Series - Comparable Validation

| Function                                                  | Description                                      |
| --------------------------------------------------------- | ------------------------------------------------ |
| `C1[T1 comparable](v1 T1, err error) T1`                  | Check error + value non-zero, return 1 value     |
| `C2[T1, T2 comparable](v1 T1, v2 T2, err error) (T1, T2)` | Check error + values non-zero, return 2 values   |
| `C3` ~ `C9`                                               | Check error + values non-zero, return 3-9 values |

> **Note:** `C0` performs the same error check as `V0`; use [must](https://github.com/yylego/must) when no values need validation.

### A Series - Slice Validation

| Function                                                               | Description                                           |
| ---------------------------------------------------------------------- | ----------------------------------------------------- |
| `A1[S1 ~[]T1, T1 any](v1 S1, err error) S1`                            | Check error + slice has elements, return 1 slice      |
| `A2[S1 ~[]T1, S2 ~[]T2, T1, T2 any](v1 S1, v2 S2, err error) (S1, S2)` | Check error + slices have elements, return 2 slices   |
| `A3` ~ `A9`                                                            | Check error + slices have elements, return 3-9 slices |

> **Note:** `A0` performs the same error check as `V0`; use [must](https://github.com/yylego/must) when no slices need validation.

### M Series - Map Validation

| Function                                                                                            | Description                                      |
| --------------------------------------------------------------------------------------------------- | ------------------------------------------------ |
| `M1[T1 ~map[K1]V1, K1 comparable, V1 any](m1 T1, err error) T1`                                     | Check error + map has entries, return 1 map      |
| `M2[T1 ~map[K1]V1, T2 ~map[K2]V2, K1, K2 comparable, V1, V2 any](m1 T1, m2 T2, err error) (T1, T2)` | Check error + maps have entries, return 2 maps   |
| `M3` ~ `M9`                                                                                         | Check error + maps have entries, return 3-9 maps |

> **Note:** `M0` performs the same error check as `V0`; use [must](https://github.com/yylego/must) when no maps need validation.

### F Series - Function Execution (Value)

| Function                                              | Description                                 |
| ----------------------------------------------------- | ------------------------------------------- |
| `F1[T1 any](run func() (T1, error)) T1`               | Execute function, check results as V1 does  |
| `F2[T1, T2 any](run func() (T1, T2, error)) (T1, T2)` | Execute function, check results as V2 does  |
| `F3` ~ `F9`                                           | Execute function, check results as V3-V9 do |

> **Note:** `F0` invokes `run()` and checks its error. Use `defer rese.F0(file.Close)` to close the file at function exit. Both `defer rese.V0(file.Close())` and `defer must.Done(file.Close())` invoke `Close` at once because Go evaluates arguments when it executes the `defer` statement.

### R Series - Function Execution (Pointer)

| Function                                                  | Description                                  |
| --------------------------------------------------------- | -------------------------------------------- |
| `R1[T1 any](run func() (*T1, error)) *T1`                 | Execute function, check pointers as P1 does  |
| `R2[T1, T2 any](run func() (*T1, *T2, error)) (*T1, *T2)` | Execute function, check pointers as P2 does  |
| `R3` ~ `R9`                                               | Execute function, check pointers as P3-P9 do |

> **Note:** `R0` and `F0` both invoke `run()` and check its error. The same `defer` rule applies.

---

## resb Package - Boolean Result Handling

The `resb` subpackage handles functions that return `(value, bool)` instead of `(value, error)`.

### Common Use Cases

```go
package main

import (
	"fmt"

	"github.com/yylego/rese/resb"
)

func lookupConfig(key string) (string, bool) {
	cfg := map[string]string{"host": "localhost", "port": "8080"}
	value, ok := cfg[key]
	return value, ok
}

func main() {
	host := resb.V1(lookupConfig("host"))
	fmt.Println(host) // localhost
}
```

---

## Related Projects

Explore more error handling packages in this ecosystem:

### Advanced Packages

- **[must](https://github.com/yylego/must)** - Must-style assertions with rich type support and detailed error context
- **[rese](https://github.com/yylego/rese)** - Result extraction with panic, focused on safe value unwrapping (this project)

### Foundation Packages

- **[done](https://github.com/yylego/done)** - Simple, focused error handling with method chaining
- **[sure](https://github.com/yylego/sure)** - Generates code that creates custom validation methods

Each package targets different use cases, from quick prototyping to production systems with comprehensive error handling.

---

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes, with tests on the main use cases
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`)
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->
