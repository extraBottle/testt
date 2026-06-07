package main

import (
	"log"
	"net/http"
	"os"
	"time"

	apiv1 "github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/api/v1"
	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/config"
	realtimeprovider "github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/providers/realtime"
	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/repository"
	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/seed"
	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/service"
	sqlitestorage "github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/storage/sqlite"
)

func main() {
	cfg := config.Load()
	repo := buildRepository(cfg)
	profileManager := buildProfileManager(cfg, repo)
	if cloner, ok := repo.(service.HomeCloner); ok {
		bootstrapMemoryHomes(cloner, profileManager)
	}
	homeService := service.NewHomeServiceWithProfiles(repo, profileManager)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           apiv1.NewRouter(homeService, buildRouterConfig(cfg)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("contextaware backend listening on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

func buildProfileManager(cfg config.Config, repo service.HomeRepository) service.ProfileManager {
	if cfg.DatabasePath != "" {
		manager, ok := repo.(service.ProfileManager)
		if ok {
			return manager
		}
	}
	profileStore, err := service.NewProfileStore(cfg.ProfileStorageDir, repo.Profiles())
	if err != nil {
		log.Fatalf("profile storage failed: %v", err)
	}
	return profileStore
}

// bootstrapMemoryHomes brings the in-memory repository back in sync with the
// ProfileStore after a restart. ProfileStore is persisted to JSON, but the
// in-memory repository's home map only contains seed entries on startup,
// so any user-created profile from a prior session has no home slot until
// we hydrate it here. The caller is responsible for the HomeCloner
// type-assertion (SQLite mode does not implement it and skips bootstrap
// entirely).
func bootstrapMemoryHomes(cloner service.HomeCloner, manager service.ProfileManager) {
	seedIDs := seedProfileIDs()
	for _, profile := range manager.Profiles() {
		if seedIDs[profile.ID] {
			continue
		}
		if err := cloner.CloneProfileHome(profile.ID, profile.Mode); err != nil {
			log.Printf("bootstrap home for %s failed: %v", profile.ID, err)
		}
	}
}

func seedProfileIDs() map[string]bool {
	fixture := seed.NewFixture()
	ids := make(map[string]bool, len(fixture.Profiles))
	for _, profile := range fixture.Profiles {
		ids[profile.ID] = true
	}
	return ids
}

func buildRouterConfig(cfg config.Config) apiv1.RouterConfig {
	return apiv1.RouterConfig{
		AllowedOrigins: cfg.AllowedOrigins,
		Realtime: realtimeprovider.NewOpenAIProvider(realtimeprovider.OpenAIConfig{
			APIKey:  cfg.OpenAIAPIKey,
			BaseURL: cfg.OpenAIRealtimeBaseURL,
			Model:   cfg.OpenAIRealtimeModel,
			Voice:   cfg.OpenAIRealtimeVoice,
		}),
	}
}

func buildRepository(cfg config.Config) service.HomeRepository {
	if cfg.DatabasePath == "" {
		return repository.NewMemoryRepository()
	}

	db, err := sqlitestorage.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("sqlite open failed: %v", err)
	}
	migration, err := os.ReadFile(cfg.MigrationPath)
	if err != nil {
		log.Fatalf("read sqlite migration failed: %v", err)
	}
	if err := sqlitestorage.Migrate(db, string(migration)); err != nil {
		log.Fatalf("sqlite migration failed: %v", err)
	}

	sqliteRepo := repository.NewSQLiteRepository(db)
	if err := sqliteRepo.SeedIfEmpty(seed.NewFixture()); err != nil {
		log.Fatalf("sqlite seed failed: %v", err)
	}
	return sqliteRepo
}
