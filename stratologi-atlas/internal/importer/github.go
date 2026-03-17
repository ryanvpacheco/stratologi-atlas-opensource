package importer

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
)

// GitHub Project configuration — set these environment variables in your fork:
//
//	GH_PROJECT_ID         — GitHub Project node ID
//	GH_STATUS_FIELD_ID    — Status field ID
//	GH_DONE_OPTION_ID     — "Done" option ID
//	GH_PROJECT_NUMBER     — Project number
//	GH_PROJECT_OWNER      — GitHub org/user that owns the project
func ghConfig() (projectID, statusFieldID, doneOptionID, projectNumber, projectOwner string) {
	projectID = os.Getenv("GH_PROJECT_ID")
	statusFieldID = os.Getenv("GH_STATUS_FIELD_ID")
	doneOptionID = os.Getenv("GH_DONE_OPTION_ID")
	projectNumber = os.Getenv("GH_PROJECT_NUMBER")
	projectOwner = os.Getenv("GH_PROJECT_OWNER")
	return
}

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
	_, _, _, projectNumber, projectOwner := ghConfig()
	cmd := exec.Command("gh", "project", "item-list", projectNumber,
		"--owner", projectOwner,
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
	projectID, statusFieldID, doneOptionID, _, _ := ghConfig()
	cmd := exec.Command("gh", "project", "item-edit",
		"--project-id", projectID,
		"--id", itemID,
		"--field-id", statusFieldID,
		"--single-select-option-id", doneOptionID,
	)

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("gh item-edit (item=%s): %w — output: %s", itemID, err, string(out))
	}
	return nil
}
