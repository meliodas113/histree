package internal

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// TimePoint represents a historical point (commit or mod time).
type TimePoint struct {
	ID      string // Commit hash or timestamp string
	Date    time.Time
	Message string // Commit message or "File mod snapshot"
}

// GetTimePoints returns sorted time points from Git or file mods.
func GetTimePoints(dir string) ([]TimePoint, error) {
	repo, err := git.PlainOpen(dir)
	if err == nil {
		// Git repo: Get commits.
		ref, err := repo.Head()
		if err != nil {
			return nil, err
		}
		cIter, err := repo.Log(&git.LogOptions{From: ref.Hash()})
		if err != nil {
			return nil, err
		}
		var points []TimePoint
		err = cIter.ForEach(func(c *object.Commit) error {
			points = append(points, TimePoint{
				ID:      c.Hash.String(),
				Date:    c.Author.When,
				Message: c.Message,
			})
			return nil
		})
		if err != nil {
			return nil, err
		}
		sort.Slice(points, func(i, j int) bool { return points[i].Date.Before(points[j].Date) })
		return points, nil
	}

	// Non-Git: Collect unique mod times from files.
	modTimes := make(map[time.Time]struct{})
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		modTimes[info.ModTime().Truncate(24*time.Hour)] = struct{}{} // Daily granularity.
		return nil
	})
	if err != nil {
		return nil, err
	}
	var points []TimePoint
	for t := range modTimes {
		points = append(points, TimePoint{
			ID:      t.Format(time.RFC3339),
			Date:    t,
			Message: "File modification snapshot",
		})
	}
	sort.Slice(points, func(i, j int) bool { return points[i].Date.Before(points[j].Date) })
	return points, nil
}

// RestoreToSandbox restores the dir state to a time point in /tmp/histree-sandbox.
func RestoreToSandbox(dir string, point TimePoint) (string, error) {
	sandbox := "/tmp/histree-sandbox"
	os.RemoveAll(sandbox) // Clear sandbox.
	os.MkdirAll(sandbox, 0755)

	repo, err := git.PlainOpen(dir)
	if err == nil {
		// Git: Checkout commit to sandbox.
		w, err := repo.Worktree()
		if err != nil {
			return "", err
		}
		err = w.Checkout(&git.CheckoutOptions{
			Hash:   plumbing.NewHash(point.ID),
			Create: false,
		})
		if err != nil {
			return "", err
		}
		// Copy checked-out files to sandbox.
		err = filepath.WalkDir(dir, func(src string, d fs.DirEntry, err error) error {
			if err != nil || src == filepath.Join(dir, ".git") {
				return err
			}
			rel, _ := filepath.Rel(dir, src)
			dest := filepath.Join(sandbox, rel)
			if d.IsDir() {
				return os.MkdirAll(dest, 0755)
			}
			return copyFile(src, dest)
		})
		// Reset to HEAD after copy.
		head, _ := repo.Head()
		w.Checkout(&git.CheckoutOptions{Hash: head.Hash()})
		return sandbox, err
	}

	// Non-Git: Copy files modified before or at the point.
	err = filepath.WalkDir(dir, func(src string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, _ := d.Info()
		if info.ModTime().After(point.Date) {
			return nil // Skip future files.
		}
		rel, _ := filepath.Rel(dir, src)
		dest := filepath.Join(sandbox, rel)
		os.MkdirAll(filepath.Dir(dest), 0755)
		return copyFile(src, dest)
	})
	return sandbox, err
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

// DiffStates compares current dir to a past point.
func DiffStates(dir string, point TimePoint) (string, error) {
	sandbox, err := RestoreToSandbox(dir, point)
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(sandbox) // Clean up after diff.

	// Use go-diff or simple os comparison.
	// For simplicity, list added/removed/modified files.
	var diff string
	err = filepath.WalkDir(dir, func(current string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || current == filepath.Join(dir, ".git") {
			return err
		}
		rel, _ := filepath.Rel(dir, current)
		past := filepath.Join(sandbox, rel)
		if _, err := os.Stat(past); os.IsNotExist(err) {
			diff += fmt.Sprintf("+ Added: %s\n", rel)
			return nil
		}
		// Compare content (simple size check for now; extend with hash).
		cInfo, _ := os.Stat(current)
		pInfo, _ := os.Stat(past)
		if cInfo.Size() != pInfo.Size() {
			diff += fmt.Sprintf("~ Modified: %s\n", rel)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	// Check for removed files.
	filepath.WalkDir(sandbox, func(past string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(sandbox, past)
		current := filepath.Join(dir, rel)
		if _, err := os.Stat(current); os.IsNotExist(err) {
			diff += fmt.Sprintf("- Removed: %s\n", rel)
		}
		return nil
	})
	if diff == "" {
		diff = "No differences."
	}
	return diff, nil
}

// FindTimePointByID finds a point by ID (commit or timestamp).
func FindTimePointByID(points []TimePoint, id string) (TimePoint, error) {
	for _, p := range points {
		if p.ID == id {
			return p, nil
		}
	}
	// Try parsing as date.
	t, err := time.Parse(time.RFC3339, id)
	if err == nil {
		for _, p := range points {
			if p.Date.Equal(t) {
				return p, nil
			}
		}
	}
	t, err = time.Parse("2006-01-02", id)
	if err == nil {
		for _, p := range points {
			if p.Date.Truncate(24 * time.Hour).Equal(t) {
				return p, nil
			}
		}
	}
	return TimePoint{}, fmt.Errorf("time point %s not found", id)
}
