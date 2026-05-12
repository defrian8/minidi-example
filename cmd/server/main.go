package main

import (
	"minidi-example/internal/bootstrap"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	bootstrap.Run()
}
