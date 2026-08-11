// Package fixtures builds privacy-safe XLSX inputs for importing tests.
package fixtures

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
)

var summaryHeaders = []string{
	"UUID", "所属城市", "一级分类", "二级分类", "店铺名称", "评分", "排行榜", "标签",
	"营业时间", "是否收费", "电话", "详细地址", "概述", "经度", "纬度", "图片链接", "评论数", "采集时间",
}

var commentHeaders = []string{"店铺UUID", "店铺名称", "用户名", "评论内容", "评论时间"}

// WorkbookOptions only changes structural/synthetic edge cases. It never accepts real-world text.
type WorkbookOptions struct {
	OmitSummarySheet          bool
	OmitSummaryHeader         string
	ExtraSheet                bool
	InvalidPrice              bool
	InvalidDate               bool
	InvalidAddress            bool
	InvalidOpening            bool
	ExternalRelationship      bool
	PackageAbsoluteTargets    bool
	MalformedExtraSheet       bool
	AdditionalSummaryRows     int
	MalformedSummaryAfterRows bool
	FirstPhone                string
}

// POIWorkbook is a minimal V1 XLSX with 14 synthetic locations and 229 synthetic comment references.
func POIWorkbook(options WorkbookOptions) []byte {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	mustWrite(writer, "[Content_Types].xml", contentTypesXML(options))
	mustWrite(writer, "_rels/.rels", `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`)
	mustWrite(writer, "xl/workbook.xml", workbookXML(options))
	mustWrite(writer, "xl/_rels/workbook.xml.rels", workbookRelationshipsXML(options))
	if !options.OmitSummarySheet {
		mustWrite(writer, "xl/worksheets/sheet1.xml", summarySheetXML(options))
	}
	mustWrite(writer, "xl/worksheets/sheet2.xml", commentSheetXML())
	if options.ExtraSheet {
		extraSheet := worksheetXML([][]string{{"synthetic"}})
		if options.MalformedExtraSheet {
			extraSheet = `<worksheet><sheetData><row><c>`
		}
		mustWrite(writer, "xl/worksheets/sheet3.xml", extraSheet)
	}
	if err := writer.Close(); err != nil {
		panic(err)
	}
	return buffer.Bytes()
}

func contentTypesXML(options WorkbookOptions) string {
	extra := ""
	if options.ExtraSheet {
		extra = `<Override PartName="/xl/worksheets/sheet3.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`
	}
	return `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/><Override PartName="/xl/worksheets/sheet2.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` + extra + `</Types>`
}

func workbookRelationshipsXML(options WorkbookOptions) string {
	targetPrefix := ""
	if options.PackageAbsoluteTargets {
		targetPrefix = "/xl/"
	}
	extra := ""
	if options.ExtraSheet {
		extra = `<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="` + targetPrefix + `worksheets/sheet3.xml"/>`
	}
	if options.ExternalRelationship {
		extra += `<Relationship Id="rExternal" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="https://example.invalid/synthetic" TargetMode="External"/>`
	}
	return `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="` + targetPrefix + `worksheets/sheet1.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="` + targetPrefix + `worksheets/sheet2.xml"/>` + extra + `</Relationships>`
}

func workbookXML(options WorkbookOptions) string {
	sheets := `<sheet name="店铺汇总表" sheetId="1" r:id="rId1"/><sheet name="评论明细表" sheetId="2" r:id="rId2"/>`
	if options.OmitSummarySheet {
		sheets = `<sheet name="评论明细表" sheetId="2" r:id="rId2"/>`
	}
	if options.ExtraSheet {
		sheets += `<sheet name="意外工作表" sheetId="3" r:id="rId3"/>`
	}
	return `<?xml version="1.0" encoding="UTF-8"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>` + sheets + `</sheets></workbook>`
}

func summarySheetXML(options WorkbookOptions) string {
	headers := append([]string(nil), summaryHeaders...)
	for index, header := range headers {
		if header == options.OmitSummaryHeader {
			headers[index] = "错误列"
		}
	}
	rows := [][]string{headers}
	for index := 0; index < 14; index++ {
		name := fmt.Sprintf("合成海鲜店 %02d", index+1)
		if index < 11 {
			name += " 最近浏览"
		}
		opening := "周一至周日 10:00-22:00"
		if index < 9 {
			opening = "周一至周日 18:00-02:00"
		}
		if options.InvalidOpening && index == 0 {
			opening = "周一至周日 24:00-02:00"
		}
		price := "¥128/人"
		if options.InvalidPrice && index == 0 {
			price = "无价格"
		}
		address := fmt.Sprintf("合成路%d号", index+1)
		if options.InvalidAddress && index == 0 {
			address = "合成大厦"
		}
		collectedAt := "2026-08-07 16:29:00"
		if options.InvalidDate && index == 0 {
			collectedAt = "invalid-date"
		}
		phone := "0755-12345678"
		if index == 0 {
			phone = "000000007610"
			if options.FirstPhone != "" {
				phone = options.FirstPhone
			}
		}
		comments := "18"
		if index == 12 {
			comments = "13"
		}
		if index == 13 {
			comments = "0"
		}
		rows = append(rows, []string{
			fmt.Sprintf("synthetic-shop-%02d", index+1), "深圳市", "美食", "海鲜河鲜", name, "4.8", "合成榜单", "海鲜", opening,
			price, phone, address, "synthetic summary", "UI加密", "未提供", "UI加密/未提供", comments, collectedAt,
		})
	}
	for index := 0; index < options.AdditionalSummaryRows; index++ {
		rows = append(rows, append([]string(nil), rows[1]...))
	}
	worksheet := worksheetXML(rows)
	if options.MalformedSummaryAfterRows {
		worksheet += `<broken`
	}
	return worksheet
}

func commentSheetXML() string {
	rows := [][]string{commentHeaders}
	for shop := 0; shop < 13; shop++ {
		count := 18
		if shop == 12 {
			count = 13
		}
		for comment := 0; comment < count; comment++ {
			rows = append(rows, []string{
				fmt.Sprintf("synthetic-shop-%02d", shop+1), fmt.Sprintf("Synthetic shop %02d", shop+1),
				fmt.Sprintf("synthetic-user-%03d", comment+1), "synthetic comment", "2026-08-07 16:29:00",
			})
		}
	}
	return worksheetXML(rows)
}

func worksheetXML(rows [][]string) string {
	var builder strings.Builder
	builder.WriteString(`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for rowIndex, row := range rows {
		builder.WriteString(fmt.Sprintf(`<row r="%d">`, rowIndex+1))
		for columnIndex, value := range row {
			builder.WriteString(fmt.Sprintf(`<c r="%s%d" t="inlineStr"><is><t>%s</t></is></c>`, columnName(columnIndex+1), rowIndex+1, xmlText(value)))
		}
		builder.WriteString(`</row>`)
	}
	builder.WriteString(`</sheetData></worksheet>`)
	return builder.String()
}

func columnName(index int) string {
	name := ""
	for index > 0 {
		index--
		name = string(rune('A'+index%26)) + name
		index /= 26
	}
	return name
}

func xmlText(value string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&apos;").Replace(value)
}

func mustWrite(writer *zip.Writer, name, value string) {
	entry, err := writer.Create(name)
	if err != nil {
		panic(err)
	}
	if _, err := entry.Write([]byte(value)); err != nil {
		panic(err)
	}
}
