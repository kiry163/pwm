package impexp

import (
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"github.com/kiry163/pwm/internal/crypto"
	"github.com/kiry163/pwm/internal/model"
	"io"
	"strings"
	"time"
)

var csvHeader = []string{"site_name", "url", "username", "password", "note", "created_at"}

// ExportCSV writes entries to the writer in CSV format.
// Header: site_name,url,username,password,note,created_at
func ExportCSV(w io.Writer, entries []model.Entry) error {
	writer := csv.NewWriter(w)

	if err := writer.Write(csvHeader); err != nil {
		return err
	}

	for _, e := range entries {
		record := []string{
			e.SiteName,
			e.URL,
			e.Username,
			e.Password,
			e.Note,
			e.CreatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	writer.Flush()
	return writer.Error()
}

// ImportCSV reads entries from the reader in CSV format.
func ImportCSV(r io.Reader) ([]model.Entry, error) {
	reader := csv.NewReader(r)

	header, err := reader.Read()
	if err != nil {
		return nil, err
	}
	if !sameHeader(header, csvHeader) {
		return nil, fmt.Errorf("invalid CSV header: expected %s", strings.Join(csvHeader, ","))
	}

	var entries []model.Entry
	line := 1

	for {
		line++
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		if len(record) != len(csvHeader) {
			return nil, fmt.Errorf("line %d: expected %d fields, got %d", line, len(csvHeader), len(record))
		}

		if strings.TrimSpace(record[0]) == "" {
			return nil, fmt.Errorf("line %d: site_name is required", line)
		}
		if strings.TrimSpace(record[2]) == "" {
			return nil, fmt.Errorf("line %d: username is required", line)
		}
		if strings.TrimSpace(record[3]) == "" {
			return nil, fmt.Errorf("line %d: password is required", line)
		}

		idBytes, err := crypto.GenerateRandomBytes(8)
		if err != nil {
			return nil, err
		}
		id := hex.EncodeToString(idBytes)

		createdAt := time.Now()
		if record[5] != "" {
			t, err := time.Parse(time.RFC3339, record[5])
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid created_at: %w", line, err)
			}
			createdAt = t
		}

		entry := model.Entry{
			ID:        id,
			SiteName:  record[0],
			URL:       record[1],
			Username:  record[2],
			Password:  record[3],
			Note:      record[4],
			CreatedAt: createdAt,
			UpdatedAt: time.Now(),
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func sameHeader(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if strings.TrimSpace(got[i]) != want[i] {
			return false
		}
	}
	return true
}
