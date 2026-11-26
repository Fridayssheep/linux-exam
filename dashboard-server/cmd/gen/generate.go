package main

import (
	"github.com/spf13/cobra"
	"github.com/zjutjh/mygo/foundation/command"
	"github.com/zjutjh/mygo/ndb"
	"gorm.io/gen"

	"app/register"
)

var tables = []string{
	"user",
	"container",
	"submission",
	"setting",
}

func main() {
	command.Execute(
		register.Boot,
		register.Command,
		func(cmd *cobra.Command, args []string) error {
			return nil
		},
	)

	g := gen.NewGenerator(gen.Config{
		OutPath: "./dao/query",
		Mode:    gen.WithDefaultQuery | gen.WithQueryInterface,
	})
	g.UseDB(ndb.Pick())

	for _, table := range tables {
		g.ApplyBasic(g.GenerateModel(table))
	}
	g.Execute()
}
