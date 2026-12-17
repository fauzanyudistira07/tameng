package main

import (
	"flag"
	"fmt"
	"log"

	"tameng-backend-go/internal/config"
	"tameng-backend-go/internal/database"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	statusOnly := flag.Bool("status", false, "tampilkan status migrasi tanpa menjalankan perubahan")
	withSeed := flag.Bool("seed", true, "jalankan seeder default setelah migrasi")
	skipDockerInspect := flag.Bool("skip-docker-inspect", false, "lewati pengecekan docker image saat seeding security_engines")
	flag.Parse()

	cfg := config.LoadConfig()
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("[MIGRATE] Gagal terhubung ke MySQL (%s:%s/%s): %v", cfg.DBHost, cfg.DBPort, cfg.DBName, err)
	}

	if *statusOnly {
		statuses, err := database.GetMigrationStatuses(db)
		if err != nil {
			log.Fatalf("[MIGRATE] Gagal membaca status migrasi: %v", err)
		}
		for _, s := range statuses {
			state := "PENDING"
			if s.Applied {
				state = fmt.Sprintf("APPLIED (%s)", s.AppliedAt.Format("2006-01-02 15:04:05"))
			}
			fmt.Printf("%-6s %-40s %s\n", s.Version, s.Name, state)
		}
		return
	}

	applied, err := database.RunMigrations(db)
	if err != nil {
		log.Fatalf("[MIGRATE] Migrasi gagal: %v", err)
	}
	fmt.Printf("Migrasi selesai (%d migrasi baru diterapkan).\n", applied)

	if *withSeed {
		if err := database.SeedDefaults(db, database.SeedOptions{SkipDockerInspect: *skipDockerInspect}); err != nil {
			log.Fatalf("[MIGRATE] Seeding default gagal: %v", err)
		}
		fmt.Println("Seeding default selesai (roles, users, scan_profiles, security_engines).")
	}
}
