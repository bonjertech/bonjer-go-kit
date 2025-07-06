package export

import (
	"fmt"

	excelize "github.com/xuri/excelize/v2"
)

type XlsxGenerate struct {
	FileName string
	Sheets   []SheetXlsxGenerate
}

type SheetXlsxGenerate struct {
	SheetName   string
	Title       []string
	Description []string
	TableHead   []string
	TableBody   [][]string
}

func (pkg *Export) XlsExport(xlsxGenerate XlsxGenerate) (filePath string, err error) {
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			return
		}
	}()

	for _, sheet := range xlsxGenerate.Sheets {
		_, err = f.NewSheet(sheet.SheetName)
		if err != nil {
			return
		}

		idxCol := 1

		for _, title := range sheet.Title {
			err = f.SetCellValue(sheet.SheetName, pkg.XlsxGetCell(1, idxCol), title)
			if err != nil {
				return
			}
			idxCol += 1
		}

		idxCol += 1 // break

		for _, description := range sheet.Description {
			err = f.SetCellValue(sheet.SheetName, pkg.XlsxGetCell(1, idxCol), description)
			if err != nil {
				return
			}
			idxCol += 1
		}

		idxCol += 1 // break

		numCol := 1
		for _, thead := range sheet.TableHead {
			err = f.SetCellValue(sheet.SheetName, pkg.XlsxGetCell(numCol, idxCol), thead)
			if err != nil {
				return
			}
			numCol += 1
		}
		idxCol += 1

		for _, tbodyRow := range sheet.TableBody {
			numCol = 1
			for _, tbodyCol := range tbodyRow {
				err = f.SetCellValue(sheet.SheetName, pkg.XlsxGetCell(numCol, idxCol), tbodyCol)
				if err != nil {
					return
				}
				numCol += 1
			}
			idxCol += 1
		}
	}

	f.SetActiveSheet(0)

	filePath = "./public/" + xlsxGenerate.FileName + ".xlsx"
	if err = f.SaveAs(filePath); err != nil {
		return
	}

	return
}

func (pkg *Export) XlsxGetCell(numCol int, idxCol int) (cellName string) {
	arrCols := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

	if numCol > 26 {
		newArrCols := arrCols
		for _, col1 := range arrCols {
			for _, col2 := range arrCols {
				newArrCols = append(newArrCols, col1+col2)
			}
		}

		cellName = fmt.Sprintf("%s%d", newArrCols[numCol-1], idxCol)
	} else {
		cellName = fmt.Sprintf("%s%d", arrCols[numCol-1], idxCol)
	}
	return
}
