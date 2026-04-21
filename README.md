
# [Section 3 | Go: The Complete Developer's Guide](https://www.udemy.com/course/go-the-complete-developers-guide/)

This project is a basic deck-of-cards simulator. It served as the entry point for understanding Go’s unique approach to types and file management.

## 💡 Dev Notes: JS/TS → Go

* **Custom Types vs. Classes:** In React/TS, we’re used to `Class` structures or `Interface` + `Object`. In Go, it feels like Types and Classes merged. You define a type (like `type deck []string`) and then attach functionality directly to it.
* **Receivers:** These feel a bit "alien" at first. It’s like writing a class method but defined *outside* the body. It’s essentially saying: *"This function belongs to any variable of this type."*
* **The "Pure" Testing:** Coming from Vitest or Jest, Go’s testing feels stripped down. There’s no `describe` or `it` blocks—just plain functions and logic. It feels "pure," even if I miss the semantics of JS testing frameworks.
* **Strong Typing & File I/O:** This is my first deep dive into a strictly typed language. The "flexing" required to convert between types is interesting—especially when handling files where you're constantly mapping between your custom types and the []byte slice required for disk I/O.
* **On the Radar:** Keeping a close eye on how this complexity scales. I want to see how these manual conversions and type assertions hold up when I move past simple strings into complex structs, deep validation, and more intricate testing scenarios.
* **Slice Shorthand:** Using `deck[start:end]` for slicing is incredibly clean. It’s a lot more intuitive than some of the array methods I’m used to in JS.
* **Error Handling:** Unlike the `try/catch` mess in JS, Go’s approach of returning errors as values is something I actually already liked and find very predictable here.

## 🛠 Features

* Custom Type declarations with function receivers.
* File system I/O (Saving and reading from the hard drive).
*
* Randomization logic for shuffling.
* Automated testing with Go's `testing` package.

## 🚀 Quick Start

```bash
# Run the program
go run main.go deck.go

# Run tests
go test
```
