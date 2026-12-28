package google

import (
	"context"
	"fmt"

	"google.golang.org/api/googleapi"
)

// CanEdit читает capabilities.canModifyContent. Запись в таблицу не вызывает.
func (c *Clients) CanEdit(ctx context.Context, spreadsheetID string) (bool, error) {
	file, err := c.Drive.Files.Get(spreadsheetID).
		Fields("capabilities/canModifyContent").
		SupportsAllDrives(true).
		Context(ctx).
		Do()
	if err != nil {
		if isNoAccess(err) {
			return false, nil
		}
		return false, fmt.Errorf("Drive files.get: %w", err)
	}
	if file.Capabilities == nil {
		return false, nil
	}
	return file.Capabilities.CanModifyContent, nil
}

func isNoAccess(err error) bool {
	apiErr, ok := err.(*googleapi.Error)
	if !ok {
		return false
	}
	return apiErr.Code == 403 || apiErr.Code == 404
}
