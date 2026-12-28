package google

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"google.golang.org/api/googleapi"
	"google.golang.org/api/sheets/v4"
)

// emptyBatchMessage — отказ Sheets API на пустой список запросов. Google
// сначала проверяет право, поэтому до этого отказа доходит только редактор.
const emptyBatchMessage = "Must specify at least one request"

// errorInfoType есть в теле отказа из-за настройки: области токена или
// выключенного API. У отказа из-за права на таблицу его нет.
const errorInfoType = "google.rpc.ErrorInfo"

// CanEdit узнаёт право на редактирование пустым batchUpdate. Таблица не меняется.
func (c *Clients) CanEdit(ctx context.Context, spreadsheetID string) (bool, error) {
	_, err := c.Sheets.Spreadsheets.BatchUpdate(spreadsheetID, &sheets.BatchUpdateSpreadsheetRequest{
		Requests:        []*sheets.Request{},
		ForceSendFields: []string{"Requests"},
	}).Context(ctx).Do()
	if err == nil {
		return true, nil
	}

	var apiErr *googleapi.Error
	if errors.As(err, &apiErr) {
		switch {
		case apiErr.Code == http.StatusBadRequest && strings.Contains(apiErr.Message, emptyBatchMessage):
			return true, nil
		case apiErr.Code == http.StatusNotFound:
			return false, nil
		case apiErr.Code == http.StatusForbidden && !strings.Contains(apiErr.Body, errorInfoType):
			return false, nil
		}
	}
	return false, fmt.Errorf("Sheets batchUpdate: %w", err)
}
