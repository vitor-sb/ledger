package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"ledger/internal/domain"
)

func parseDate(w http.ResponseWriter, field, value string) (time.Time, bool) {
	date, err := time.Parse(domain.DateLayout, value)
	if err != nil {
		writeBadRequest(w, field+": use YYYY-MM-DD")
		return time.Time{}, false
	}
	return date, true
}

func optionalInt(value string, defaultValue int) (int, error) {
	if value == "" {
		return defaultValue, nil
	}
	return strconv.Atoi(value)
}

// decodeJSONBody rejects unknown fields and bodies over 1 MiB.
func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeBadRequest(w, "malformed JSON: "+err.Error())
		return false
	}
	return true
}

// decodeOptionalJSONBody is like decodeJSONBody but accepts an empty body.
func decodeOptionalJSONBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil && !errors.Is(err, io.EOF) {
		writeBadRequest(w, "malformed JSON: "+err.Error())
		return false
	}
	return true
}
