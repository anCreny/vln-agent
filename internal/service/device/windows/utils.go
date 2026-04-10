package windows

import (
	"fmt"
	"main/internal/repository/windows/powershell/models"
	"slices"
	"strings"
	"time"
)

func waitForStatus(targetStatus models.Status, getStatusFunc func() (models.Status, error), retryes int) error {
	funcLabel := fmt.Sprintf("[wait-for-status-%s]", targetStatus)

	if retryes <= 0 {
		return nil
	}

	var tryCount int

	for {

		if tryCount == retryes {
			return fmt.Errorf("%s Превышено время ожидания статуса %s", funcLabel, targetStatus)
		}

		currentStatus, err := getStatusFunc()
		if err != nil {
			return fmt.Errorf("%s Ошибка при получении статуса: %v", funcLabel, err)
		}

		if currentStatus == targetStatus {
			return nil
		}

		tryCount++

		time.Sleep(350 * time.Millisecond)

	}

}

func waitForStatuses(targetStatuses []models.Status, getStatusFunc func() (models.Status, error), retryes int) error {
	var statuses []string
	for _, status := range targetStatuses {
		statuses = append(statuses, string(status))
	}
	funcLabel := fmt.Sprintf("[wait-for-statuses-%s]", strings.Join(statuses, "-"))

	if retryes <= 0 {
		return nil
	}

	var tryCount int

	for {

		if tryCount == retryes {
			return fmt.Errorf("%s Превышено время ожидания однго из статусов %s", funcLabel, strings.Join(statuses, " "))
		}

		currentStatus, err := getStatusFunc()
		if err != nil {
			return fmt.Errorf("%s Ошибка при получении статуса: %v", funcLabel, err)
		}

		if slices.Contains(targetStatuses, currentStatus) {
			return nil
		}

		tryCount++

		time.Sleep(350 * time.Millisecond)

	}

}
