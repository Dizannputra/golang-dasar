# Belajar Golang (Go Programming Basics) 

This repository contains a collection of source code and execution screenshots from learning the fundamentals of the Go (Golang) programming language, covering basic syntax, control structures, functions, pointers, structs, methods, and interfaces.

## 📚 Summary of Topics Learned

Based on the `golang-dasar/` directory structure, here are the topics covered in this project:

1. **Program Entry Point & Basic Structure (`main.go`, `2_struktur-dasar/struktur.go`)**
   - Understanding Go packages (`package main`), importing standard libraries (`fmt`), and basic program structure.
2. **Variables, Constants & Data Types (`variable.go`, `konstanta.go`, `tipe-data.go`)**
   - Declaring variables (`var` and short declaration `:=`), defining constants (`const`), and exploring primitive data types (Integers, Floats, Booleans, Strings).
3. **Operators (`operator.go`)**
   - Performing arithmetic, relational/comparison, and logical operations in Go.
4. **Control Flow (`control-flow.go`)**
   - Implementing conditional statements (`if`, `else if`, `else`, `switch`) and looping constructs (`for`).
5. **Arrays (`array.go`)**
   - Declaring, initializing, and iterating through fixed-size arrays.
6. **Functions (`function.go`)**
   - Defining reusable functions with parameters, return values, and multiple return values.
7. **Pointers (`pointer.go`)**
   - Understanding memory addresses (`&`) and pointer dereferencing (`*`) for passing references.
8. **Structs & Methods (`struct.go`, `method.go`)**
   - Creating custom composite data types using `struct` and attaching behavior to them using receiver functions (`method`).
9. **Interfaces (`interface.go`)**
   - Implementing polymorphism and abstraction in Go using `interface` definitions.

## 📂 Directory Structure

```text
belajar-golang/
├── golang-dasar/              # Main Go source code directory
│   ├── 2_struktur-dasar/      # Basic Go structure module
│   │   └── struktur.go
│   ├── array.go               # Array exercises
│   ├── control-flow.go        # Conditionals & loops
│   ├── function.go            # Function definitions & calls
│   ├── interface.go           # Interface implementation
│   ├── konstanta.go           # Constants declaration
│   ├── main.go                # Hello World / entry point script
│   ├── method.go              # Struct methods
│   ├── operator.go            # Arithmetic, comparison & logical operators
│   ├── pointer.go             # Pointers and memory references
│   ├── struct.go              # Struct data types
│   ├── tipe-data.go           # Primitive data types
│   └── variable.go            # Variable declarations
├── screenshot/                # Execution output screenshots (tutorial #1 - #13)
├── .gitignore                 # Files/folders ignored by Git
├── go.mod                     # Go module definition file
└── README.md                  # Project documentation
```

## 🚀 How to Run the Programs

Make sure you have **Go** installed on your system, then follow these steps:

1. **Clone this repository**:
   ```bash
   git clone https://github.com/Dizannputra/belajar-golang.git
   cd belajar-golang
   ```

2. **Tidy/Verify Module Dependencies** (optional):
   ```bash
   go mod tidy
   ```

3. **Run a Go Program**:
   Execute any `.go` file directly using the `go run` command:
   ```bash
   go run golang-dasar/main.go
   ```
   *(Replace `golang-dasar/main.go` with any other file path you wish to run, such as `golang-dasar/struct.go` or `golang-dasar/pointer.go`).*