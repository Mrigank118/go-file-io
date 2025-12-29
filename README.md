# File I/O Tool

A simple command-line tool written in Go to demonstrate basic file operations.

## Features
- Create files
- Write (overwrite) files
- Append data to files
- Read file contents

## Usage
```bash
go run main.go touch  data.txt
go run main.go write  data.txt "hello"
go run main.go append data.txt "world"
go run main.go read   data.txt
