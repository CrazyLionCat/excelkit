package xlsx

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestBuildWorkbookWithOptions(t *testing.T) {
	workbook, err := BuildWorkbookWithOptions(WorkbookSpec{
		Sheets: []SheetSpec{
			{
				Name:           "演示模板",
				ValidationRows: 20,
				Columns: []ColumnSpec{
					{Header: "部门名称", Required: true, Comment: "请填写系统中的部门名称。", Width: 20},
					{Header: "用户性别", Dropdown: []string{"男", "女", "未知"}, Comment: "请从下拉中选择。", Width: 14},
					{Header: "用户昵称", Width: 16},
				},
				Rows: [][]string{
					{"研发部", "男", "张三"},
					{"研发部", "女", "李四"},
					{"财务部", "未知", "王五"},
				},
				AutoMergeColumns: []int{0},
			},
		},
	})
	if err != nil {
		t.Fatalf("build workbook: %v", err)
	}

	file, err := excelize.OpenReader(bytes.NewReader(workbook))
	if err != nil {
		t.Fatalf("open workbook: %v", err)
	}
	defer func() {
		_ = file.Close()
	}()

	rows, err := file.GetRows("演示模板")
	if err != nil {
		t.Fatalf("get rows: %v", err)
	}
	if len(rows) != 4 || rows[0][0] != "部门名称" || rows[1][0] != "研发部" {
		t.Fatalf("unexpected rows: %#v", rows)
	}

	comments, err := file.GetComments("演示模板")
	if err != nil {
		t.Fatalf("get comments: %v", err)
	}
	commentByCell := make(map[string]string, len(comments))
	for _, comment := range comments {
		commentByCell[comment.Cell] = comment.Text
	}
	if !strings.Contains(commentByCell["A1"], "必填字段") {
		t.Fatalf("required comment missing: %q", commentByCell["A1"])
	}
	if !strings.Contains(commentByCell["B1"], "下拉") {
		t.Fatalf("dropdown comment missing: %q", commentByCell["B1"])
	}

	validations, err := file.GetDataValidations("演示模板")
	if err != nil {
		t.Fatalf("get validations: %v", err)
	}
	validationByRange := make(map[string]*excelize.DataValidation, len(validations))
	for _, validation := range validations {
		validationByRange[validation.Sqref] = validation
	}
	requiredValidation, ok := validationByRange["A2:A21"]
	if !ok || requiredValidation.Type != "custom" || !strings.Contains(requiredValidation.Formula1, "LEN(TRIM(A2))>0") {
		t.Fatalf("required validation mismatch: %#v", requiredValidation)
	}
	dropdownValidation, ok := validationByRange["B2:B21"]
	if !ok || dropdownValidation.Type != "list" || !strings.Contains(dropdownValidation.Formula1, "男,女,未知") {
		t.Fatalf("dropdown validation mismatch: %#v", dropdownValidation)
	}

	mergedCells, err := file.GetMergeCells("演示模板")
	if err != nil {
		t.Fatalf("get merged cells: %v", err)
	}
	if len(mergedCells) != 1 || mergedCells[0].GetStartAxis() != "A2" || mergedCells[0].GetEndAxis() != "A3" {
		t.Fatalf("unexpected merged cells: %#v", mergedCells)
	}
}

func TestBuildWorkbookAndParseFirstSheet(t *testing.T) {
	workbook, err := BuildWorkbook([]string{"用户账号", "用户昵称"}, [][]string{{"zhangsan", "张三"}})
	if err != nil {
		t.Fatalf("build workbook: %v", err)
	}
	rows, err := ParseFirstSheet("user.xlsx", workbook)
	if err != nil {
		t.Fatalf("parse first sheet: %v", err)
	}
	if len(rows) != 2 || rows[1][0] != "zhangsan" || rows[1][1] != "张三" {
		t.Fatalf("unexpected parsed rows: %#v", rows)
	}
}

func TestParseFirstSheetRejectsUnsupportedFile(t *testing.T) {
	_, err := ParseFirstSheet("user.csv", []byte("a,b"))
	if err == nil || !strings.Contains(err.Error(), "unsupported excel file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateRows(t *testing.T) {
	headerIndex, err := ValidateRows([][]string{
		{"部门名称", "用户账号", "用户昵称"},
		{"研发部", "zhangsan", "张三"},
	}, ImportSchema{
		Columns: []ImportColumn{
			{Header: "部门名称", Required: true},
			{Header: "用户账号", Required: true},
			{Header: "用户昵称", Required: true},
		},
	})
	if err != nil {
		t.Fatalf("validate rows: %v", err)
	}
	if headerIndex["部门名称"] != 0 || headerIndex["用户账号"] != 1 || headerIndex["用户昵称"] != 2 {
		t.Fatalf("unexpected header index: %#v", headerIndex)
	}

	_, err = ValidateRows([][]string{
		{"部门名称", "用户账号", "用户昵称"},
		{"研发部", "", "张三"},
	}, ImportSchema{
		Columns: []ImportColumn{
			{Header: "部门名称", Required: true},
			{Header: "用户账号", Required: true},
			{Header: "用户昵称", Required: true},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "第2行的用户账号不能为空") {
		t.Fatalf("unexpected validate error: %v", err)
	}
}
