package cmd

import (
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"product-service/config"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Run database migrations",
	Long:  "Run database migrations by executing SQL files in order",
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.NewConfig()
		db, err := cfg.ConnectionPostgres()
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
			return
		}

		// Get SQL DB instance
		sqlDB, err := db.DB.DB()
		if err != nil {
			log.Fatalf("Failed to get SQL DB instance: %v", err)
			return
		}
		defer sqlDB.Close()

		// Find all .up.sql files
		files, err := filepath.Glob("database/migrations/*.up.sql")
		if err != nil {
			log.Fatalf("Failed to find migration files: %v", err)
			return
		}

		// Sort files by name (they are numbered)
		sort.Strings(files)

		fmt.Println("Running migrations...")

		for _, file := range files {
			fmt.Printf("Executing %s...\n", filepath.Base(file))

			// Read SQL file
			sqlContent, err := ioutil.ReadFile(file)
			if err != nil {
				log.Fatalf("Failed to read migration file %s: %v", file, err)
				return
			}

			// Split by semicolon and execute each statement
			statements := strings.Split(string(sqlContent), ";")
			for _, stmt := range statements {
				stmt = strings.TrimSpace(stmt)
				if stmt == "" {
					continue
				}

				if _, err := sqlDB.Exec(stmt); err != nil {
					log.Fatalf("Failed to execute migration %s: %v", file, err)
					return
				}
			}

			fmt.Printf("✓ %s completed\n", filepath.Base(file))
		}

		fmt.Println("All migrations completed successfully!")
	},
}

func init() {
	rootCmd.AddCommand(migrateCmd)
}
