package orgfile

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// SavedView is a named, saved split-pane layout — which file is open in the
// primary pane, and (if the second pane was open) which file is open there
// and how the space was split between them — so a user can restore "the
// same two files opened in the same windows" with one click instead of
// re-opening and re-splitting by hand every time.
type SavedView struct {
	Name        string  `json:"name"`
	PrimaryFile string  `json:"primaryFile"`
	SplitOpen   bool    `json:"splitOpen"`
	SecondFile  string  `json:"secondFile,omitempty"`
	SplitRatio  float64 `json:"splitRatio,omitempty"`
}

func savedViewsPath() (string, error) {
	dir, err := epicorgConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "saved-views.json"), nil
}

// LoadSavedViews reads the saved-view list. A missing file returns an empty
// list, not an error.
func LoadSavedViews() ([]SavedView, error) {
	path, err := savedViewsPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return []SavedView{}, nil
	}
	if err != nil {
		return nil, err
	}
	var views []SavedView
	if err := json.Unmarshal(data, &views); err != nil {
		return []SavedView{}, nil // tolerate a corrupt file rather than failing the whole request
	}
	return views, nil
}

// SaveSavedViews writes the full saved-view list.
func SaveSavedViews(views []SavedView) error {
	path, err := savedViewsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(views, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
