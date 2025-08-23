package internal

import (
	"testing"
	"time"
)

func TestTimePointCreation(t *testing.T) {
	now := time.Now()
	point := TimePoint{
		ID:      "test123",
		Date:    now,
		Message: "Test message",
		Type:    "test",
	}

	if point.ID != "test123" {
		t.Errorf("Expected ID 'test123', got '%s'", point.ID)
	}

	if !point.Date.Equal(now) {
		t.Errorf("Expected date %v, got %v", now, point.Date)
	}

	if point.Message != "Test message" {
		t.Errorf("Expected message 'Test message', got '%s'", point.Message)
	}

	if point.Type != "test" {
		t.Errorf("Expected type 'test', got '%s'", point.Type)
	}
}

func TestFindTimePointByID(t *testing.T) {
	points := []TimePoint{
		{ID: "abc123", Date: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), Message: "First", Type: "git"},
		{ID: "def456", Date: time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC), Message: "Second", Type: "git"},
	}

	// Test exact ID match
	point, err := FindTimePointByID(points, "abc123")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if point.ID != "abc123" {
		t.Errorf("Expected ID 'abc123', got '%s'", point.ID)
	}

	// Test non-existent ID
	_, err = FindTimePointByID(points, "xyz789")
	if err == nil {
		t.Error("Expected error for non-existent ID")
	}
}

func TestDateParsing(t *testing.T) {
	points := []TimePoint{
		{ID: "abc123", Date: time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC), Message: "Test", Type: "git"},
	}

	// Test date format YYYY-MM-DD
	point, err := FindTimePointByID(points, "2024-01-15")
	if err != nil {
		t.Errorf("Expected no error for date format, got %v", err)
	}
	if point.ID != "abc123" {
		t.Errorf("Expected ID 'abc123', got '%s'", point.ID)
	}

	// Test date format YYYY-MM-DD HH:MM
	point, err = FindTimePointByID(points, "2024-01-15 12:00")
	if err != nil {
		t.Errorf("Expected no error for datetime format, got %v", err)
	}
	if point.ID != "abc123" {
		t.Errorf("Expected ID 'abc123', got '%s'", point.ID)
	}
}

func TestFileCache(t *testing.T) {
	cache := &FileCache{
		LastScan: time.Now(),
		ModTimes: make(map[string]time.Time),
	}

	// Test cache operations
	testPath := "/test/path/file.txt"
	testTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	cache.ModTimes[testPath] = testTime

	if cachedTime, exists := cache.ModTimes[testPath]; !exists {
		t.Error("Expected cached time to exist")
	} else if !cachedTime.Equal(testTime) {
		t.Errorf("Expected cached time %v, got %v", testTime, cachedTime)
	}
}

func TestConfigDefaults(t *testing.T) {
	config := DefaultConfig()

	if config.SandboxDir == "" {
		t.Error("Expected sandbox directory to be set")
	}

	if config.DateFormat == "" {
		t.Error("Expected date format to be set")
	}

	if config.CacheDuration == 0 {
		t.Error("Expected cache duration to be set")
	}

	if config.Theme.PrimaryColor == "" {
		t.Error("Expected primary color to be set")
	}
}
