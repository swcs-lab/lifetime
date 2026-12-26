package backups

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"lifetime/server/core/archive"
	"lifetime/server/core/response"
	"lifetime/server/middlewares"
)

// BackupFile represents a downloadable SQLite database file in storage/.
type BackupFile struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"` // main or yearly
	SizeBytes  int64  `json:"size_bytes"`
	SizeHuman  string `json:"size_human"`
	ModifiedAt string `json:"modified_at"`
}

// Routes registers JWT-protected SQLite backup list and download endpoints.
func Routes(v1 fiber.Router, db *gorm.DB, records *archive.RecordStore, jwtSecret string) {
	group := v1.Group("/backups", middlewares.RequireAuth(jwtSecret))

	group.Get("/", func(c *fiber.Ctx) error {
		dir := records.StorageDir()
		entries, err := os.ReadDir(dir)
		if err != nil {
			return response.Error(c, fiber.StatusInternalServerError, err.Error(), "backup_list_failed")
		}

		files := make([]BackupFile, 0, len(entries))
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".db") {
				continue
			}
			info, infoErr := e.Info()
			if infoErr != nil {
				continue
			}
			kind := "yearly"
			if e.Name() == "database.db" || e.Name() == "lifetime.db" {
				kind = "main"
			}
			files = append(files, BackupFile{
				Name:       e.Name(),
				Kind:       kind,
				SizeBytes:  info.Size(),
				SizeHuman:  formatBytes(info.Size()),
				ModifiedAt: info.ModTime().Local().Format("2006-01-02 15:04:05"),
			})
		}

		sort.Slice(files, func(i, j int) bool {
			if files[i].Kind != files[j].Kind {
				return files[i].Kind == "main"
			}
			return files[i].Name > files[j].Name
		})

		return response.Success(c, files)
	})

	group.Get("/:filename/download", func(c *fiber.Ctx) error {
		rawName := c.Params("filename")
		safeName := filepath.Base(rawName)
		if safeName != rawName || !strings.HasSuffix(safeName, ".db") || strings.Contains(safeName, "..") {
			return response.Error(c, fiber.StatusBadRequest, "Invalid backup filename", "invalid_filename")
		}

		fullPath := filepath.Join(records.StorageDir(), safeName)
		if _, err := os.Stat(fullPath); err != nil {
			return response.Error(c, fiber.StatusNotFound, "Backup file not found", "not_found")
		}

		db.Exec("PRAGMA wal_checkpoint(PASSIVE);")
		records.CheckpointAll()

		c.Set(fiber.HeaderContentDisposition, fmt.Sprintf(`attachment; filename="%s"`, safeName))
		c.Set(fiber.HeaderContentType, "application/x-sqlite3")
		return c.SendFile(fullPath, false)
	})
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

var _ = time.Second
