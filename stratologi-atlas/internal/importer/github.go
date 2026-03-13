package importer

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

// GitHub Project constants for Stratologi Atlas import tracking.
// Override these via environment variables when running in your own fork.
const (
	ghProjectID      = "PVT_kwHOBiHac84BRp0w"
	ghStatusFieldID  = "PVTSSF_lAHOBiHac84BRp0wzg_azyI"
	ghDoneOptionID   = "98236657"
	ghProjectNumber  = "13"
	ghProjectOwner   = "stratologi"
)

// ProjectItem represents a single item in the GitHub Project board.
type ProjectItem struct {
	// ID is the node ID used by the GitHub GraphQL API (required for item-edit).
	ID string
	// Title is the raw issue title, e.g. "[america] Dados: Brasil".
	Title string
	// Status is the current column/status value, e.g. "Todo" or "Done".
	Status string
}

// ghItemListResponse mirrors the JSON structure returned by
// `gh project item-list --format json`.
type ghItemListResponse struct {
	Items []ghItem `json:"items"`
}

type ghItem struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// ListTodoItems returns all project items whose status is "Todo".
// It shells out to `gh project item-list` and parses the JSON output.
func ListTodoItems() ([]ProjectItem, error) {
	cmd := exec.Command("gh", "project", "item-list", ghProjectNumber,
		"--owner", ghProjectOwner,
		"--format", "json",
		"--limit", "200",
	)

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh item-list: %w", err)
	}

	var resp ghItemListResponse
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("gh item-list parse: %w", err)
	}

	var result []ProjectItem
	for _, item := range resp.Items {
		if item.Status == "Todo" {
			result = append(result, ProjectItem{
				ID:     item.ID,
				Title:  item.Title,
				Status: item.Status,
			})
		}
	}
	return result, nil
}

// MarkDone sets the status of a project item to "Done" via `gh project item-edit`.
func MarkDone(itemID string) error {
	cmd := exec.Command("gh", "project", "item-edit",
		"--project-id", ghProjectID,
		"--id", itemID,
		"--field-id", ghStatusFieldID,
		"--single-select-option-id", ghDoneOptionID,
	)

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("gh item-edit (item=%s): %w — output: %s", itemID, err, string(out))
	}
	return nil
}
