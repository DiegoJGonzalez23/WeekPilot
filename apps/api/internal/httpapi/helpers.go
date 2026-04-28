package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type errorEnvelope struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type optionalString struct {
	Set   bool
	Value *string
}

func (o *optionalString) UnmarshalJSON(data []byte) error {
	o.Set = true

	if string(data) == "null" {
		o.Value = nil
		return nil
	}

	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	o.Value = &value
	return nil
}

type optionalInt32 struct {
	Set   bool
	Value int32
}

func (o *optionalInt32) UnmarshalJSON(data []byte) error {
	o.Set = true

	var value int32
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	o.Value = value
	return nil
}

type optionalInt16 struct {
	Set   bool
	Value int16
}

func (o *optionalInt16) UnmarshalJSON(data []byte) error {
	o.Set = true

	var value int16
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	o.Value = value
	return nil
}

type optionalTime struct {
	Set   bool
	Value *time.Time
}

func (o *optionalTime) UnmarshalJSON(data []byte) error {
	o.Set = true

	if string(data) == "null" {
		o.Value = nil
		return nil
	}

	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return err
	}

	o.Value = &parsed
	return nil
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	if decoder.More() {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorEnvelope{
		Error: apiError{
			Code:    code,
			Message: message,
		},
	})
}

func stringPointerOrNil(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func parseUUID(raw string) (pgtype.UUID, error) {
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return pgtype.UUID{}, err
	}

	return pgtype.UUID{Bytes: parsed, Valid: true}, nil
}

func uuidToString(value pgtype.UUID) string {
	if !value.Valid {
		return ""
	}

	return uuid.UUID(value.Bytes).String()
}

func textFromPointer(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}

	return pgtype.Text{
		String: *value,
		Valid:  true,
	}
}

func timeFromPointer(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}

	return pgtype.Timestamptz{
		Time:  value.UTC(),
		Valid: true,
	}
}

func textToPointer(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}

	text := value.String
	return &text
}

func timeToPointer(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}

	ts := value.Time.UTC()
	return &ts
}

func parseClockTime(raw string) (pgtype.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return pgtype.Time{}, nil
	}

	parsed, err := time.Parse("15:04", raw)
	if err != nil {
		return pgtype.Time{}, err
	}

	return pgtype.Time{
		Microseconds: int64(parsed.Hour())*int64(time.Hour/time.Microsecond) +
			int64(parsed.Minute())*int64(time.Minute/time.Microsecond),
		Valid: true,
	}, nil
}

func timeOfDayToPointer(value pgtype.Time) *string {
	if !value.Valid {
		return nil
	}

	totalMinutes := value.Microseconds / int64(time.Minute/time.Microsecond)
	hours := totalMinutes / 60
	minutes := totalMinutes % 60
	formatted := time.Date(0, 1, 1, int(hours), int(minutes), 0, 0, time.UTC).Format("15:04")
	return &formatted
}
