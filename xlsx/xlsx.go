package xlsx

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

const (
	ContentType           = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	defaultSheetName      = "Sheet1"
	defaultValidationRows = 200
	defaultHeaderRow      = 1
)

// ColumnSpec describes a column's export and import-template behavior.
type ColumnSpec struct {
	Header       string
	Width        float64
	Required     bool
	Comment      string
	Dropdown     []string
	InputMessage string
	ErrorMessage string
}

// SheetSpec describes one worksheet.
type SheetSpec struct {
	Name             string
	HeaderRow        int
	ValidationRows   int
	Columns          []ColumnSpec
	Rows             [][]string
	AutoMergeColumns []int
}

// WorkbookSpec describes a workbook with one or more sheets.
type WorkbookSpec struct {
	Sheets []SheetSpec
}

// ImportColumn describes one imported column's validation rules.
type ImportColumn struct {
	Header   string
	Required bool
}

// ImportSchema describes import-template headers and required columns.
type ImportSchema struct {
	HeaderRow int
	Columns   []ImportColumn
}

// BuildWorkbook builds a basic single-sheet xlsx workbook.
func BuildWorkbook(headers []string, rows [][]string) ([]byte, error) {
	columns := make([]ColumnSpec, 0, len(headers))
	for _, header := range headers {
		columns = append(columns, ColumnSpec{Header: header})
	}

	return BuildWorkbookWithOptions(WorkbookSpec{
		Sheets: []SheetSpec{
			{
				Columns: columns,
				Rows:    rows,
			},
		},
	})
}

// BuildWorkbookWithOptions builds an xlsx workbook with comments, validations,
// multiple sheets, and optional auto-merged columns.
func BuildWorkbookWithOptions(spec WorkbookSpec) ([]byte, error) {
	file := excelize.NewFile()
	defer func() {
		_ = file.Close()
	}()

	sheets := spec.Sheets
	if len(sheets) == 0 {
		sheets = []SheetSpec{{}}
	}

	headerStyleID, requiredHeaderStyleID, err := buildStyles(file)
	if err != nil {
		return nil, err
	}

	firstSheetName := normalizeSheetName(sheets[0].Name, 0)
	file.SetSheetName(defaultSheetName, firstSheetName)
	if err := buildSheet(file, firstSheetName, normalizeSheetSpec(sheets[0]), headerStyleID, requiredHeaderStyleID); err != nil {
		return nil, err
	}

	for index := 1; index < len(sheets); index++ {
		sheetName := normalizeSheetName(sheets[index].Name, index)
		if _, err := file.NewSheet(sheetName); err != nil {
			return nil, fmt.Errorf("create sheet: %w", err)
		}
		if err := buildSheet(file, sheetName, normalizeSheetSpec(sheets[index]), headerStyleID, requiredHeaderStyleID); err != nil {
			return nil, err
		}
	}

	file.SetActiveSheet(0)

	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("write workbook: %w", err)
	}
	return buffer.Bytes(), nil
}

func buildStyles(file *excelize.File) (int, int, error) {
	headerStyleID, err := file.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#E8F4FF"},
			Pattern: 1,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "#D9D9D9", Style: 1},
			{Type: "right", Color: "#D9D9D9", Style: 1},
			{Type: "top", Color: "#D9D9D9", Style: 1},
			{Type: "bottom", Color: "#D9D9D9", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err != nil {
		return 0, 0, fmt.Errorf("create header style: %w", err)
	}

	requiredHeaderStyleID, err := file.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Color: "#C62828",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#FDECEC"},
			Pattern: 1,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "#D9D9D9", Style: 1},
			{Type: "right", Color: "#D9D9D9", Style: 1},
			{Type: "top", Color: "#D9D9D9", Style: 1},
			{Type: "bottom", Color: "#D9D9D9", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err != nil {
		return 0, 0, fmt.Errorf("create required header style: %w", err)
	}

	return headerStyleID, requiredHeaderStyleID, nil
}

func buildSheet(file *excelize.File, sheetName string, spec SheetSpec, headerStyleID int, requiredHeaderStyleID int) error {
	headerRow := spec.HeaderRow
	for columnIndex, column := range spec.Columns {
		cellName, err := excelize.CoordinatesToCellName(columnIndex+1, headerRow)
		if err != nil {
			return fmt.Errorf("build header cell name: %w", err)
		}
		if err := file.SetCellValue(sheetName, cellName, column.Header); err != nil {
			return fmt.Errorf("set header cell value: %w", err)
		}

		styleID := headerStyleID
		if column.Required {
			styleID = requiredHeaderStyleID
		}
		if err := file.SetCellStyle(sheetName, cellName, cellName, styleID); err != nil {
			return fmt.Errorf("set header style: %w", err)
		}

		if column.Width > 0 {
			columnName, err := excelize.ColumnNumberToName(columnIndex + 1)
			if err != nil {
				return fmt.Errorf("build column name: %w", err)
			}
			if err := file.SetColWidth(sheetName, columnName, columnName, column.Width); err != nil {
				return fmt.Errorf("set column width: %w", err)
			}
		}

		if comment := buildHeaderComment(column); comment != "" {
			if err := file.AddComment(sheetName, excelize.Comment{
				Cell:   cellName,
				Author: "excelkit",
				Text:   comment,
				Width:  240,
				Height: 100,
			}); err != nil {
				return fmt.Errorf("add comment: %w", err)
			}
		}
	}

	for rowIndex, row := range spec.Rows {
		for columnIndex, value := range row {
			cellName, err := excelize.CoordinatesToCellName(columnIndex+1, headerRow+rowIndex+1)
			if err != nil {
				return fmt.Errorf("build data cell name: %w", err)
			}
			if err := file.SetCellValue(sheetName, cellName, value); err != nil {
				return fmt.Errorf("set data cell value: %w", err)
			}
		}
	}

	if err := applyColumnValidations(file, sheetName, spec); err != nil {
		return err
	}
	if err := applyAutoMerge(file, sheetName, spec); err != nil {
		return err
	}
	return nil
}

func applyColumnValidations(file *excelize.File, sheetName string, spec SheetSpec) error {
	startRow := spec.HeaderRow + 1
	endRow := spec.HeaderRow + maxInt(spec.ValidationRows, len(spec.Rows))
	if endRow < startRow {
		return nil
	}

	for columnIndex, column := range spec.Columns {
		columnName, err := excelize.ColumnNumberToName(columnIndex + 1)
		if err != nil {
			return fmt.Errorf("build validation column name: %w", err)
		}
		cellRange := fmt.Sprintf("%s%d:%s%d", columnName, startRow, columnName, endRow)

		if len(column.Dropdown) > 0 {
			dv := excelize.NewDataValidation(!column.Required)
			dv.Sqref = cellRange
			if err := dv.SetDropList(column.Dropdown); err != nil {
				return fmt.Errorf("set dropdown list: %w", err)
			}
			dv.SetInput("填写提示", validationInputMessage(column))
			dv.SetError(excelize.DataValidationErrorStyleStop, "填写错误", validationErrorMessage(column))
			if err := file.AddDataValidation(sheetName, dv); err != nil {
				return fmt.Errorf("add dropdown validation: %w", err)
			}
			continue
		}

		if !column.Required {
			continue
		}

		dv := excelize.NewDataValidation(false)
		dv.Sqref = cellRange
		dv.Type = "custom"
		dv.Formula1 = fmt.Sprintf("LEN(TRIM(%s%d))>0", columnName, startRow)
		dv.SetInput("填写提示", validationInputMessage(column))
		dv.SetError(excelize.DataValidationErrorStyleStop, "填写错误", validationErrorMessage(column))
		if err := file.AddDataValidation(sheetName, dv); err != nil {
			return fmt.Errorf("add required validation: %w", err)
		}
	}

	return nil
}

func applyAutoMerge(file *excelize.File, sheetName string, spec SheetSpec) error {
	if len(spec.AutoMergeColumns) == 0 || len(spec.Rows) == 0 {
		return nil
	}

	headerRow := spec.HeaderRow
	for _, columnIndex := range spec.AutoMergeColumns {
		if columnIndex < 0 {
			continue
		}

		start := 0
		for start < len(spec.Rows) {
			value := rowValue(spec.Rows[start], columnIndex)
			end := start + 1
			for end < len(spec.Rows) && value != "" && rowValue(spec.Rows[end], columnIndex) == value {
				end++
			}

			if value != "" && end-start > 1 {
				topCell, err := excelize.CoordinatesToCellName(columnIndex+1, headerRow+start+1)
				if err != nil {
					return fmt.Errorf("build merge start cell: %w", err)
				}
				bottomCell, err := excelize.CoordinatesToCellName(columnIndex+1, headerRow+end)
				if err != nil {
					return fmt.Errorf("build merge end cell: %w", err)
				}
				if err := file.MergeCell(sheetName, topCell, bottomCell); err != nil {
					return fmt.Errorf("merge cells: %w", err)
				}
			}

			if end == start+1 {
				start++
				continue
			}
			start = end
		}
	}

	return nil
}

func buildHeaderComment(column ColumnSpec) string {
	parts := make([]string, 0, 2)
	if column.Required {
		parts = append(parts, "必填字段")
	}
	if comment := strings.TrimSpace(column.Comment); comment != "" {
		parts = append(parts, comment)
	}
	return strings.Join(parts, "\n")
}

func validationInputMessage(column ColumnSpec) string {
	if message := strings.TrimSpace(column.InputMessage); message != "" {
		return message
	}
	if len(column.Dropdown) > 0 {
		return fmt.Sprintf("请从下拉选项中选择“%s”。", column.Header)
	}
	return fmt.Sprintf("“%s”为必填字段。", column.Header)
}

func validationErrorMessage(column ColumnSpec) string {
	if message := strings.TrimSpace(column.ErrorMessage); message != "" {
		return message
	}
	if len(column.Dropdown) > 0 {
		return fmt.Sprintf("“%s”只能填写预设选项。", column.Header)
	}
	return fmt.Sprintf("“%s”不能为空。", column.Header)
}

func normalizeSheetSpec(spec SheetSpec) SheetSpec {
	if spec.HeaderRow <= 0 {
		spec.HeaderRow = defaultHeaderRow
	}
	if spec.ValidationRows <= 0 {
		spec.ValidationRows = defaultValidationRows
	}
	if spec.Rows == nil {
		spec.Rows = [][]string{}
	}
	if spec.Columns == nil {
		spec.Columns = []ColumnSpec{}
	}
	if spec.AutoMergeColumns == nil {
		spec.AutoMergeColumns = []int{}
	}
	return spec
}

func normalizeSheetName(name string, index int) string {
	name = strings.TrimSpace(name)
	if name != "" {
		return name
	}
	if index == 0 {
		return defaultSheetName
	}
	return fmt.Sprintf("Sheet%d", index+1)
}

func rowValue(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}

func maxInt(left int, right int) int {
	if left > right {
		return left
	}
	return right
}

// ParseFirstSheet reads rows from the first worksheet in an OOXML workbook.
func ParseFirstSheet(fileName string, data []byte) ([][]string, error) {
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".xlsx", ".xlsm", ".xltx", ".xltm":
	default:
		return nil, fmt.Errorf("unsupported excel file: %s", ext)
	}

	file, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("open workbook: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()

	sheetList := file.GetSheetList()
	if len(sheetList) == 0 {
		return nil, fmt.Errorf("workbook has no sheets")
	}

	rows, err := file.GetRows(sheetList[0])
	if err != nil {
		return nil, fmt.Errorf("read first sheet: %w", err)
	}
	return rows, nil
}

// ValidateRows validates import-template headers and required columns.
func ValidateRows(rows [][]string, schema ImportSchema) (map[string]int, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("导入文件不能为空")
	}

	headerRow := schema.HeaderRow
	if headerRow <= 0 {
		headerRow = defaultHeaderRow
	}
	if len(rows) < headerRow {
		return nil, fmt.Errorf("导入文件缺少表头")
	}

	headers := rows[headerRow-1]
	headerIndex := make(map[string]int, len(schema.Columns))
	for _, column := range schema.Columns {
		headerIndex[column.Header] = -1
	}

	for index, header := range headers {
		header = strings.TrimSpace(header)
		if _, ok := headerIndex[header]; ok {
			headerIndex[header] = index
		}
	}

	for _, column := range schema.Columns {
		if headerIndex[column.Header] < 0 {
			return nil, fmt.Errorf("导入模板表头缺少字段：%s", column.Header)
		}
	}

	for rowIndex := headerRow; rowIndex < len(rows); rowIndex++ {
		row := rows[rowIndex]
		if isEmptyRow(row) {
			continue
		}

		for _, column := range schema.Columns {
			if !column.Required {
				continue
			}
			cellIndex := headerIndex[column.Header]
			if cellIndex < len(row) && strings.TrimSpace(row[cellIndex]) != "" {
				continue
			}
			return nil, fmt.Errorf("第%d行的%s不能为空", rowIndex+1, column.Header)
		}
	}

	return headerIndex, nil
}

func isEmptyRow(row []string) bool {
	for _, item := range row {
		if strings.TrimSpace(item) != "" {
			return false
		}
	}
	return true
}
