package csv

import (
	"encoding/csv"
	"log"
	"os"
	"strings"

	"github.com/gocarina/gocsv"
)

func ReadingAndMappingCSV(csvPath string) ([]PrintingDataDTO, error) {
	file, err := os.Open(csvPath)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Fatal("Ошибка закрытия файла")
		}
	}()

	reader := csv.NewReader(file)
	reader.Comma = ';'

	var data []PrintingDataDTO
	if err := gocsv.UnmarshalCSV(reader, &data); err != nil {
		return nil, err
	}

	// Почему для типа печати добавляется лишний пробел
	for i := range data {
		data[i].PrinterType = strings.TrimSpace(data[i].PrinterType)
	}

	return data, nil
}
