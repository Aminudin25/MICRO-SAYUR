package cmd

import (
	"log"
	"product-service/config"
	"product-service/database/seeds"

	"github.com/spf13/cobra"
)

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Run database seeders",
	Long:  "Run database seeders to populate initial data",
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.NewConfig()
		db, err := cfg.ConnectionPostgres()
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
			return
		}

		// Get GORM DB instance
		gormDB := db.DB

		log.Println("Running seeders...")

		seeds.SeedCategory(gormDB)

		log.Println("All seeders completed successfully!")
	},
}

func init() {
	rootCmd.AddCommand(seedCmd)
}
