package domain

import "time"

type User struct {
	ID         int
	TelegramID int64

	AromaType               *string
	AromaTypeExplanation    *string
	AromaTypeFamilies       []byte    // JSONB stored as raw JSON
	AromaSurveyCompletedAt  *time.Time
}
