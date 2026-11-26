package service

import (
	"fmt"
	"math"

	"github.com/xuri/excelize/v2"
)

// 图片与单元格边框之间保留的像素间距
const picturePadding = 8.0

// pictureArea 计算「从锚点单元格到所在合并区域右下角」的可用像素尺寸。
// 模板里图片锚点通常位于合并单元格内部（左侧/上方留给标题），
// 因此不能直接用整个合并区域，否则图片会压到标题或越界。
func pictureArea(book *excelize.File, sheet, anchor string) (int, int, error) {
	startCol, startRow, err := excelize.CellNameToCoordinates(anchor)
	if err != nil {
		return 0, 0, err
	}

	endCol, endRow := startCol, startRow
	merges, err := book.GetMergeCells(sheet)
	if err != nil {
		return 0, 0, err
	}

	for _, merge := range merges {
		firstCol, firstRow, err := excelize.CellNameToCoordinates(merge.GetStartAxis())
		if err != nil {
			continue
		}

		lastCol, lastRow, err := excelize.CellNameToCoordinates(merge.GetEndAxis())
		if err != nil {
			continue
		}

		if startCol >= firstCol && startCol <= lastCol && startRow >= firstRow && startRow <= lastRow {
			endCol, endRow = lastCol, lastRow
			break
		}
	}

	width, height := 0, 0

	for col := startCol; col <= endCol; col++ {
		width += columnPixels(book, sheet, col)
	}

	for row := startRow; row <= endRow; row++ {
		height += rowPixels(book, sheet, row)
	}

	if width <= int(picturePadding*2) || height <= int(picturePadding*2) {
		return 0, 0, fmt.Errorf("图片区域过小：%s %dx%d", anchor, width, height)
	}

	return width, height, nil
}

// placePicture 把「区域内偏移」换算成「锚点单元格 + 单元格内偏移」。
// excelize 的两点锚点会把 OffsetX/OffsetY 限制在锚点单元格内，
// 直接给大偏移会被截断，导致图片靠左上而不是居中。
func placePicture(book *excelize.File, sheet, anchor string, offsetX, offsetY float64) (string, int, int, error) {
	col, row, err := excelize.CellNameToCoordinates(anchor)
	if err != nil {
		return "", 0, 0, err
	}

	dx, dy := int(math.Round(offsetX)), int(math.Round(offsetY))

	for i := 0; i < 200; i++ {
		width := columnPixels(book, sheet, col)
		if width <= 0 || dx < width {
			break
		}

		dx -= width
		col++
	}

	for i := 0; i < 2000; i++ {
		height := rowPixels(book, sheet, row)
		if height <= 0 || dy < height {
			break
		}

		dy -= height
		row++
	}

	cell, err := excelize.CoordinatesToCellName(col, row)
	if err != nil {
		return "", 0, 0, err
	}

	return cell, dx, dy, nil
}

// 与 excelize 内部换算保持一致：列宽 * 8 px、行高 * 4/3.4 pt
func columnPixels(book *excelize.File, sheet string, col int) int {
	name, err := excelize.ColumnNumberToName(col)
	if err != nil {
		return 0
	}

	width, err := book.GetColWidth(sheet, name)
	if err != nil {
		return 0
	}

	return int(width*8 + 0.5)
}

func rowPixels(book *excelize.File, sheet string, row int) int {
	height, err := book.GetRowHeight(sheet, row)
	if err != nil {
		return 0
	}

	return int(math.Ceil(4.0 / 3.4 * height))
}
