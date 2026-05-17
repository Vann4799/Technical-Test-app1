package services

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ledongthuc/pdf"
	"github.com/xuri/excelize/v2"
)

const maxAgentFileBytes = 5 * 1024 * 1024

func ParseAgentFile(filename string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", nil
	}
	if len(data) > maxAgentFileBytes {
		return "", NewValidationError(map[string]string{"file": "Ukuran file maksimal 5MB"})
	}

	switch strings.ToLower(filepath.Ext(filename)) {
	case ".csv":
		return parseCSVPreview(data)
	case ".xlsx":
		return parseXLSXPreview(data)
	case ".pdf":
		return parsePDFText(filename, data)
	default:
		return "", NewValidationError(map[string]string{"file": "Format file hanya mendukung CSV, XLSX, atau PDF"})
	}
}

func parseCSVPreview(data []byte) (string, error) {
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return "", NewValidationError(map[string]string{"file": "CSV tidak bisa dibaca"})
	}
	return rowsToPromptTable(rows, 80), nil
}

func parseXLSXPreview(data []byte) (string, error) {
	workbook, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return "", NewValidationError(map[string]string{"file": "Excel tidak bisa dibaca"})
	}
	defer workbook.Close()

	var rows [][]string
	for _, sheet := range workbook.GetSheetList() {
		sheetRows, err := workbook.GetRows(sheet)
		if err != nil {
			return "", err
		}
		rows = append(rows, []string{"Sheet: " + sheet})
		rows = append(rows, sheetRows...)
		if len(rows) >= 80 {
			break
		}
	}
	return rowsToPromptTable(rows, 80), nil
}

func parsePDFText(filename string, data []byte) (string, error) {
	temp, err := os.CreateTemp("", "agent-upload-*.pdf")
	if err != nil {
		return "", err
	}
	defer os.Remove(temp.Name())
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return "", err
	}
	if err := temp.Close(); err != nil {
		return "", err
	}

	file, reader, err := pdf.Open(temp.Name())
	if err != nil {
		return "", NewValidationError(map[string]string{"file": "PDF tidak bisa dibaca"})
	}
	defer file.Close()

	textReader, err := reader.GetPlainText()
	if err != nil {
		return "", NewValidationError(map[string]string{"file": "PDF tidak memiliki teks yang bisa diparse"})
	}
	var output bytes.Buffer
	if _, err := io.Copy(&output, textReader); err != nil {
		return "", err
	}
	content := strings.TrimSpace(output.String())
	if content == "" {
		return "", NewValidationError(map[string]string{"file": "PDF kosong atau hanya berisi gambar"})
	}
	return fmt.Sprintf("PDF %s:\n%s", filename, limitText(content, 12000)), nil
}

func rowsToPromptTable(rows [][]string, maxRows int) string {
	var builder strings.Builder
	for index, row := range rows {
		if index >= maxRows {
			builder.WriteString("\n...data dipotong untuk menjaga ukuran prompt")
			break
		}
		builder.WriteString(strings.Join(row, " | "))
		builder.WriteString("\n")
	}
	return strings.TrimSpace(builder.String())
}

func limitText(value string, maxRunes int) string {
	runes := []rune(value)
	if len(runes) <= maxRunes {
		return value
	}
	return string(runes[:maxRunes]) + "\n...konten dipotong"
}
