package main

import (
	"os"

	"github.com/argentumcode/mysql-csv-importer/cmd"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	if err := cmd.NewRootCoomand().Execute(); err != nil {
		os.Exit(1)
	}
}
