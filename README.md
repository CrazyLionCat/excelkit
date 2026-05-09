# excelkit

`excelkit` 是一个轻量 Excel 导入导出工具包，基于 `github.com/xuri/excelize/v2` 封装常见业务用法。它不依赖 Web 框架、数据库或具体业务模型，适合在后台管理系统里生成导出文件、生成导入模板、读取上传的 xlsx 并做基础校验。

## 安装

```bash
go get github.com/CrazyLionCat/excelkit
```

## 包结构

- `xlsx`：生成 xlsx、读取首个工作表、校验导入模板。
- `exportutil`：导出时常用的值格式化，例如时间、布尔值、字典标签。

## 生成基础 Excel

最简单的导出只需要表头和二维字符串行数据。

```go
package main

import (
	"os"

	"github.com/CrazyLionCat/excelkit/xlsx"
)

func main() {
	data, err := xlsx.BuildWorkbook(
		[]string{"用户账号", "用户昵称", "状态"},
		[][]string{
			{"zhangsan", "张三", "正常"},
			{"lisi", "李四", "停用"},
		},
	)
	if err != nil {
		panic(err)
	}

	if err := os.WriteFile("users.xlsx", data, 0o644); err != nil {
		panic(err)
	}
}
```

在 HTTP 接口中返回文件时，可以使用 `xlsx.ContentType` 设置响应类型。

```go
w.Header().Set("Content-Type", xlsx.ContentType)
w.Header().Set("Content-Disposition", `attachment; filename="users.xlsx"`)
_, _ = w.Write(data)
```

## 生成带样式和校验的导入模板

`BuildWorkbookWithOptions` 支持表头样式、必填列标记、批注、下拉选项、列宽、默认校验行数。

```go
data, err := xlsx.BuildWorkbookWithOptions(xlsx.WorkbookSpec{
	Sheets: []xlsx.SheetSpec{
		{
			Name:           "用户导入",
			ValidationRows: 200,
			Columns: []xlsx.ColumnSpec{
				{
					Header:   "用户账号",
					Required: true,
					Comment:  "登录账号，必须唯一。",
					Width:    20,
				},
				{
					Header:   "用户昵称",
					Required: true,
					Width:    18,
				},
				{
					Header:   "用户性别",
					Dropdown: []string{"男", "女", "未知"},
					Comment:  "请从下拉选项中选择。",
					Width:    14,
				},
			},
		},
	},
})
if err != nil {
	return err
}
```

字段说明：

- `Header`：表头文本。
- `Width`：列宽，大于 0 时生效。
- `Required`：必填列，表头会高亮，并添加非空校验。
- `Comment`：表头批注。
- `Dropdown`：下拉选项，有值时会添加 Excel 数据校验。
- `InputMessage`：自定义输入提示。
- `ErrorMessage`：自定义校验错误提示。
- `ValidationRows`：从表头下一行开始，给多少行添加数据校验，默认 200。

## 多 Sheet 导出

```go
data, err := xlsx.BuildWorkbookWithOptions(xlsx.WorkbookSpec{
	Sheets: []xlsx.SheetSpec{
		{
			Name: "用户",
			Columns: []xlsx.ColumnSpec{
				{Header: "账号"},
				{Header: "昵称"},
			},
			Rows: [][]string{
				{"zhangsan", "张三"},
			},
		},
		{
			Name: "部门",
			Columns: []xlsx.ColumnSpec{
				{Header: "部门名称"},
				{Header: "负责人"},
			},
			Rows: [][]string{
				{"研发部", "王五"},
			},
		},
	},
})
_, _ = data, err
```

## 自动合并连续相同单元格

`AutoMergeColumns` 使用从 0 开始的列索引。下面示例会把第一列中连续相同的“研发部”合并。

```go
data, err := xlsx.BuildWorkbookWithOptions(xlsx.WorkbookSpec{
	Sheets: []xlsx.SheetSpec{
		{
			Name: "用户",
			Columns: []xlsx.ColumnSpec{
				{Header: "部门"},
				{Header: "姓名"},
			},
			Rows: [][]string{
				{"研发部", "张三"},
				{"研发部", "李四"},
				{"财务部", "王五"},
			},
			AutoMergeColumns: []int{0},
		},
	},
})
_, _ = data, err
```

## 读取上传的 Excel

`ParseFirstSheet` 会校验文件扩展名，并读取第一个工作表。当前支持 `.xlsx`、`.xlsm`、`.xltx`、`.xltm`。

```go
rows, err := xlsx.ParseFirstSheet(fileName, fileBytes)
if err != nil {
	return err
}

for _, row := range rows {
	_ = row
}
```

## 校验导入表头和必填列

`ValidateRows` 会检查模板表头是否齐全，并检查非空数据行中的必填列。返回值是表头名到列索引的映射，方便后续读取每一列。

```go
headerIndex, err := xlsx.ValidateRows(rows, xlsx.ImportSchema{
	HeaderRow: 1,
	Columns: []xlsx.ImportColumn{
		{Header: "用户账号", Required: true},
		{Header: "用户昵称", Required: true},
		{Header: "用户性别", Required: false},
	},
})
if err != nil {
	return err
}

for rowIndex := 1; rowIndex < len(rows); rowIndex++ {
	row := rows[rowIndex]
	username := cell(row, headerIndex["用户账号"])
	nickname := cell(row, headerIndex["用户昵称"])
	_, _ = username, nickname
}
```

辅助读取函数可以按业务自己写：

```go
func cell(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}
```

## 导出值格式化

```go
package yourpkg

import (
	"time"

	"github.com/CrazyLionCat/excelkit/exportutil"
)

func buildRow(status string, enabled bool, createdAt time.Time) []string {
	statusLabels := map[string]string{
		"0": "正常",
		"1": "停用",
	}

	return []string{
		exportutil.MapLabel(status, statusLabels),
		exportutil.BoolText(enabled),
		exportutil.FormatTime(createdAt),
	}
}
```

可用函数：

- `FormatTime(time.Time)`：零值返回空字符串，否则返回 `yyyy-MM-dd HH:mm:ss`。
- `FormatTimePtr(*time.Time)`：nil 返回空字符串。
- `BoolText(bool)`：`true` 返回 `是`，`false` 返回 `否`。
- `MapLabel(value, labels)`：按映射表转 label，找不到时保留原值。

## 设计边界

- `excelkit` 只处理 Excel 文件和通用格式化，不直接操作 HTTP、数据库、ORM 或业务 DTO。
- 行数据使用 `[][]string`，业务层负责把自己的结构体转换为字符串。
- 导入校验只做表头和必填列校验，字典合法性、唯一性、数据库存在性等应放在业务层处理。
