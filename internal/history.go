package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// Logger for the package
var logger = log.New(os.Stderr, "[HISTREE] ", log.LstdFlags)

// FileCache for performance optimization
type FileCache struct {
	LastScan time.Time
	ModTimes map[string]time.Time
	mu       sync.RWMutex
}

var fileCache = &FileCache{
	ModTimes: make(map[string]time.Time),
}

// TimePoint represents a historical point (commit or mod time).
type TimePoint struct {
	ID      string // Commit hash or timestamp string
	Date    time.Time
	Message string // Commit message or "File mod snapshot"
	Type    string // "git" or "file"
}

// GetTimePoints returns sorted time points from Git, snapshots, and file mods.
func GetTimePoints(dir string) ([]TimePoint, error) {
	logger.Printf("Scanning directory: %s", dir)

	var allPoints []TimePoint

	// Get Git commits if available
	repo, err := git.PlainOpen(dir)
	if err == nil {
		logger.Printf("Git repository detected, scanning commits")
		// Git repo: Get commits.
		ref, err := repo.Head()
		if err != nil {
			return nil, fmt.Errorf("failed to get HEAD: %w", err)
		}
		cIter, err := repo.Log(&git.LogOptions{From: ref.Hash()})
		if err != nil {
			return nil, fmt.Errorf("failed to get commit log: %w", err)
		}
		err = cIter.ForEach(func(c *object.Commit) error {
			allPoints = append(allPoints, TimePoint{
				ID:      c.Hash.String(),
				Date:    c.Author.When,
				Message: strings.TrimSpace(strings.Split(c.Message, "\n")[0]), // First line only
				Type:    "git",
			})
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("failed to iterate commits: %w", err)
		}
		logger.Printf("Found %d Git commits", len(allPoints))
	} else {
		logger.Printf("No Git repository, scanning file modification times")
		// Non-Git: Collect unique mod times from files with caching
		filePoints, err := getFileModTimePoints(dir)
		if err != nil {
			return nil, fmt.Errorf("failed to scan file modification times: %w", err)
		}
		allPoints = append(allPoints, filePoints...)
		logger.Printf("Found %d file modification time points", len(filePoints))
	}

	// Get snapshots
	snapshots, err := getSnapshots(dir)
	if err != nil {
		logger.Printf("Warning: failed to load snapshots: %v", err)
	} else {
		allPoints = append(allPoints, snapshots...)
		logger.Printf("Found %d snapshots", len(snapshots))
	}

	// Sort all points by date
	sort.Slice(allPoints, func(i, j int) bool { return allPoints[i].Date.Before(allPoints[j].Date) })

	logger.Printf("Total time points: %d", len(allPoints))
	return allPoints, nil
}

// getFileModTimePoints gets time points from file modification times with caching
func getFileModTimePoints(dir string) ([]TimePoint, error) {
	fileCache.mu.Lock()
	defer fileCache.mu.Unlock()

	// Check if cache is still valid (within 5 minutes)
	if time.Since(fileCache.LastScan) < 5*time.Minute {
		logger.Printf("Using cached file modification times")
		var points []TimePoint
		for path, modTime := range fileCache.ModTimes {
			if strings.HasPrefix(path, dir) {
				points = append(points, TimePoint{
					ID:      modTime.Format(time.RFC3339),
					Date:    modTime,
					Message: "File modification snapshot",
					Type:    "file",
				})
			}
		}
		sort.Slice(points, func(i, j int) bool { return points[i].Date.Before(points[j].Date) })
		return points, nil
	}

	// Clear and rebuild cache
	fileCache.ModTimes = make(map[string]time.Time)

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil // Skip files we can't read
		}
		// Group by daily granularity for better organization
		modTime := info.ModTime().Truncate(24 * time.Hour)
		fileCache.ModTimes[path] = modTime
		return nil
	})
	if err != nil {
		return nil, err
	}

	fileCache.LastScan = time.Now()

	// Convert to time points
	modTimes := make(map[time.Time]struct{})
	for _, modTime := range fileCache.ModTimes {
		modTimes[modTime] = struct{}{}
	}

	var points []TimePoint
	for t := range modTimes {
		points = append(points, TimePoint{
			ID:      t.Format(time.RFC3339),
			Date:    t,
			Message: "File modification snapshot",
			Type:    "file",
		})
	}
	sort.Slice(points, func(i, j int) bool { return points[i].Date.Before(points[j].Date) })
	return points, nil
}

// RestoreToSandbox restores the dir state to a time point in a cross-platform temp directory.
func RestoreToSandbox(dir string, point TimePoint) (string, error) {
	// Cross-platform temp directory
	sandbox := filepath.Join(os.TempDir(), "histree-sandbox")
	logger.Printf("Creating sandbox at: %s", sandbox)

	// Clear existing sandbox
	if err := os.RemoveAll(sandbox); err != nil {
		return "", fmt.Errorf("failed to clear sandbox: %w", err)
	}
	if err := os.MkdirAll(sandbox, 0755); err != nil {
		return "", fmt.Errorf("failed to create sandbox: %w", err)
	}

	repo, err := git.PlainOpen(dir)
	if err == nil && point.Type == "git" {
		logger.Printf("Restoring Git commit: %s", point.ID[:8])
		// Git: Checkout commit to sandbox.
		w, err := repo.Worktree()
		if err != nil {
			return "", fmt.Errorf("failed to get worktree: %w", err)
		}
		err = w.Checkout(&git.CheckoutOptions{
			Hash:   plumbing.NewHash(point.ID),
			Create: false,
		})
		if err != nil {
			return "", fmt.Errorf("failed to checkout commit: %w", err)
		}
		// Copy checked-out files to sandbox.
		err = filepath.WalkDir(dir, func(src string, d fs.DirEntry, err error) error {
			if err != nil || src == filepath.Join(dir, ".git") {
				return nil
			}
			rel, _ := filepath.Rel(dir, src)
			dest := filepath.Join(sandbox, rel)
			if d.IsDir() {
				return os.MkdirAll(dest, 0755)
			}
			return copyFile(src, dest)
		})
		if err != nil {
			return "", fmt.Errorf("failed to copy files to sandbox: %w", err)
		}
		// Reset to HEAD after copy.
		head, _ := repo.Head()
		w.Checkout(&git.CheckoutOptions{Hash: head.Hash()})
		logger.Printf("Successfully restored Git commit to sandbox")
		return sandbox, nil
	}

	logger.Printf("Restoring file state from: %s", point.Date.Format("2006-01-02 15:04"))
	// Non-Git: Copy files modified before or at the point.
	err = filepath.WalkDir(dir, func(src string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, _ := d.Info()
		if info.ModTime().After(point.Date) {
			return nil // Skip future files.
		}
		rel, _ := filepath.Rel(dir, src)
		dest := filepath.Join(sandbox, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		return copyFile(src, dest)
	})
	if err != nil {
		return "", fmt.Errorf("failed to copy files to sandbox: %w", err)
	}

	logger.Printf("Successfully restored file state to sandbox")
	return sandbox, nil
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// DiffStates compares current dir to a past point with enhanced diff functionality.
func DiffStates(dir string, point TimePoint) (string, error) {
	logger.Printf("Generating diff against: %s", point.Date.Format("2006-01-02 15:04"))

	sandbox, err := RestoreToSandbox(dir, point)
	if err != nil {
		return "", fmt.Errorf("failed to create sandbox for diff: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(sandbox); err != nil {
			logger.Printf("Warning: failed to clean up sandbox: %v", err)
		}
	}()

	// Enhanced diff with content comparison
	var diff strings.Builder
	diff.WriteString(fmt.Sprintf("Diff against %s (%s):\n", point.Date.Format("2006-01-02 15:04"), point.Type))
	diff.WriteString(strings.Repeat("-", 50) + "\n")

	// Track statistics
	var added, removed, modified int

	err = filepath.WalkDir(dir, func(current string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || current == filepath.Join(dir, ".git") {
			return nil
		}
		rel, _ := filepath.Rel(dir, current)
		past := filepath.Join(sandbox, rel)
		if _, err := os.Stat(past); os.IsNotExist(err) {
			diff.WriteString(fmt.Sprintf("+ Added: %s\n", rel))
			added++
			return nil
		}

		// Enhanced content comparison
		if isFileModified(current, past) {
			diff.WriteString(fmt.Sprintf("~ Modified: %s\n", rel))
			modified++
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("failed to scan current directory: %w", err)
	}

	// Check for removed files.
	err = filepath.WalkDir(sandbox, func(past string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(sandbox, past)
		current := filepath.Join(dir, rel)
		if _, err := os.Stat(current); os.IsNotExist(err) {
			diff.WriteString(fmt.Sprintf("- Removed: %s\n", rel))
			removed++
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("failed to scan past directory: %w", err)
	}

	// Summary
	diff.WriteString(strings.Repeat("-", 50) + "\n")
	diff.WriteString(fmt.Sprintf("Summary: +%d added, -%d removed, ~%d modified\n", added, removed, modified))

	if added == 0 && removed == 0 && modified == 0 {
		diff.WriteString("No differences found.")
	}

	return diff.String(), nil
}

// isFileModified compares two files for modifications
func isFileModified(current, past string) bool {
	cInfo, err := os.Stat(current)
	if err != nil {
		return true
	}
	pInfo, err := os.Stat(past)
	if err != nil {
		return true
	}

	// Check size first (fast)
	if cInfo.Size() != pInfo.Size() {
		return true
	}

	// Check modification time
	if !cInfo.ModTime().Equal(pInfo.ModTime()) {
		return true
	}

	// For small files, do content comparison
	if cInfo.Size() < 1024*1024 { // 1MB threshold
		return !filesEqual(current, past)
	}

	return false
}

// filesEqual does a basic content comparison
func filesEqual(file1, file2 string) bool {
	f1, err := os.Open(file1)
	if err != nil {
		return false
	}
	defer f1.Close()

	f2, err := os.Open(file2)
	if err != nil {
		return false
	}
	defer f2.Close()

	// Compare first 1KB for quick check
	buf1 := make([]byte, 1024)
	buf2 := make([]byte, 1024)

	n1, _ := f1.Read(buf1)
	n2, _ := f2.Read(buf2)

	if n1 != n2 {
		return false
	}

	return string(buf1[:n1]) == string(buf2[:n2])
}

// FindTimePointByID finds a point by ID (commit or timestamp) with better error messages.
func FindTimePointByID(points []TimePoint, id string) (TimePoint, error) {
	// Try exact ID match first
	for _, p := range points {
		if p.ID == id {
			return p, nil
		}
	}

	// Try parsing as RFC3339 timestamp
	if t, err := time.Parse(time.RFC3339, id); err == nil {
		for _, p := range points {
			if p.Date.Equal(t) {
				return p, nil
			}
		}
		return TimePoint{}, fmt.Errorf("no time point found for timestamp %s", id)
	}

	// Try parsing as date (YYYY-MM-DD)
	if t, err := time.Parse("2006-01-02", id); err == nil {
		for _, p := range points {
			if p.Date.Truncate(24 * time.Hour).Equal(t) {
				return p, nil
			}
		}
		return TimePoint{}, fmt.Errorf("no time point found for date %s", id)
	}

	// Try parsing as date with time (YYYY-MM-DD HH:MM)
	if t, err := time.Parse("2006-01-02 15:04", id); err == nil {
		for _, p := range points {
			if p.Date.Truncate(time.Minute).Equal(t) {
				return p, nil
			}
		}
		return TimePoint{}, fmt.Errorf("no time point found for datetime %s", id)
	}

	return TimePoint{}, fmt.Errorf("time point '%s' not found. Try using 'histree list' to see available options", id)
}

// OpenGitRepo opens a Git repository if it exists
func OpenGitRepo(dir string) (*git.Repository, error) {
	return git.PlainOpen(dir)
}

// CreateSnapshot creates a manual snapshot of the current directory state
func CreateSnapshot(dir string, message string) (*TimePoint, error) {
	// Create a unique ID based on current timestamp
	id := time.Now().Format("2006-01-02T15-04-05")

	snapshot := &TimePoint{
		ID:      id,
		Date:    time.Now(),
		Message: message,
		Type:    "snapshot",
	}

	// Store snapshot to disk
	if err := storeSnapshot(dir, snapshot); err != nil {
		return nil, fmt.Errorf("failed to store snapshot: %w", err)
	}

	return snapshot, nil
}

// storeSnapshot stores a snapshot to disk
func storeSnapshot(dir string, snapshot *TimePoint) error {
	snapshotsDir := filepath.Join(dir, ".histree")
	if err := os.MkdirAll(snapshotsDir, 0755); err != nil {
		return fmt.Errorf("failed to create snapshots directory: %w", err)
	}

	// Create snapshot metadata file
	metadataFile := filepath.Join(snapshotsDir, snapshot.ID+".json")
	metadata := map[string]interface{}{
		"id":      snapshot.ID,
		"date":    snapshot.Date.Format(time.RFC3339),
		"message": snapshot.Message,
		"type":    snapshot.Type,
	}

	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal snapshot metadata: %w", err)
	}

	if err := os.WriteFile(metadataFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write snapshot metadata: %w", err)
	}

	// Create snapshot directory with files
	snapshotDir := filepath.Join(snapshotsDir, snapshot.ID)
	if err := os.MkdirAll(snapshotDir, 0755); err != nil {
		return fmt.Errorf("failed to create snapshot directory: %w", err)
	}

	// Copy current files to snapshot directory
	err = filepath.WalkDir(dir, func(src string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || src == filepath.Join(dir, ".git") || src == filepath.Join(dir, ".histree") {
			return nil
		}
		rel, _ := filepath.Rel(dir, src)
		dest := filepath.Join(snapshotDir, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		return copyFile(src, dest)
	})

	if err != nil {
		return fmt.Errorf("failed to copy files to snapshot: %w", err)
	}

	logger.Printf("Snapshot stored at: %s", snapshotDir)
	return nil
}

// getSnapshots retrieves all stored snapshots
func getSnapshots(dir string) ([]TimePoint, error) {
	snapshotsDir := filepath.Join(dir, ".histree")
	if _, err := os.Stat(snapshotsDir); os.IsNotExist(err) {
		return nil, nil // No snapshots directory
	}

	var snapshots []TimePoint

	entries, err := os.ReadDir(snapshotsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read snapshots directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		metadataFile := filepath.Join(snapshotsDir, entry.Name())
		data, err := os.ReadFile(metadataFile)
		if err != nil {
			logger.Printf("Warning: failed to read snapshot metadata %s: %v", entry.Name(), err)
			continue
		}

		var metadata map[string]interface{}
		if err := json.Unmarshal(data, &metadata); err != nil {
			logger.Printf("Warning: failed to parse snapshot metadata %s: %v", entry.Name(), err)
			continue
		}

		dateStr, ok := metadata["date"].(string)
		if !ok {
			continue
		}

		date, err := time.Parse(time.RFC3339, dateStr)
		if err != nil {
			logger.Printf("Warning: failed to parse snapshot date %s: %v", dateStr, err)
			continue
		}

		snapshot := TimePoint{
			ID:      metadata["id"].(string),
			Date:    date,
			Message: metadata["message"].(string),
			Type:    metadata["type"].(string),
		}

		snapshots = append(snapshots, snapshot)
	}

	return snapshots, nil
}

// RestoreDirectory restores the current directory to a time point (dangerous operation)
func RestoreDirectory(dir string, point TimePoint) error {
	logger.Printf("Restoring directory to: %s", point.Date.Format("2006-01-02 15:04"))

	// First create a backup of current state
	backupDir := filepath.Join(os.TempDir(), "histree-backup-"+time.Now().Format("20060102-150405"))
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}

	// Copy current files to backup
	err := filepath.WalkDir(dir, func(src string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || src == filepath.Join(dir, ".git") {
			return nil
		}
		rel, _ := filepath.Rel(dir, src)
		dest := filepath.Join(backupDir, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		return copyFile(src, dest)
	})
	if err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	logger.Printf("Backup created at: %s", backupDir)

	// Now restore to the target time point
	sandbox, err := RestoreToSandbox(dir, point)
	if err != nil {
		return fmt.Errorf("failed to restore to sandbox: %w", err)
	}

	// Clear current directory (except .git)
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == filepath.Join(dir, ".git") {
			return nil
		}
		if d.IsDir() {
			return os.RemoveAll(path)
		}
		return os.Remove(path)
	})
	if err != nil {
		return fmt.Errorf("failed to clear current directory: %w", err)
	}

	// Copy restored files to current directory
	err = filepath.WalkDir(sandbox, func(src string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(sandbox, src)
		dest := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		return copyFile(src, dest)
	})
	if err != nil {
		return fmt.Errorf("failed to copy restored files: %w", err)
	}

	// Clean up sandbox
	os.RemoveAll(sandbox)

	logger.Printf("Directory successfully restored. Backup available at: %s", backupDir)
	return nil
}
