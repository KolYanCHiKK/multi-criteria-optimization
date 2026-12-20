package main

import (
	"fmt"
	"log"

	"optimiztions/lesson/internal"
	"optimiztions/lesson/pkg/csv"
)

const (
	csvFilePath = "data/FDM_PLAplus_213_raw (1).csv"
	graphPath   = "results/pareto_front.png"
)

func main() {
	// Чтение исходных данных
	data, err := csv.ReadingAndMappingCSV(
		csvFilePath,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Количество образцов:", len(data))

	// Определение параметров математической модели
	params := internal.DefaultParameters()

	// Вычисление геометрических параметров, массы и жесткости.
	results, err := internal.Processing(data, params)
	if err != nil {
		log.Fatal(err)
	}

	// Многокритериальная оптимизация
	err = internal.ParetoOptimization(results)
	if err != nil {
		log.Fatal(err)
	}

	// Получение фронта Парето
	paretoFront := internal.GetParetoFront(results)

	// Вывод статистики.
	fmt.Println("\nРЕЗУЛЬТАТЫ ОПТИМИЗАЦИИ:")
	fmt.Printf("\tВсего решений: %d\n", len(results))
	fmt.Printf("\tПарето-оптимальных решений: %d\n", len(paretoFront))
	fmt.Printf("\tДоминируемых решений: %d\n", len(results)-len(paretoFront))

	paretoPercent := float64(len(paretoFront)) /
		float64(len(results)) * 100

	fmt.Printf("\tДоля оптимальных решений: %.2f%%\n", paretoPercent)

	// Вывод Парето-оптимальных решений.
	fmt.Println("\nФРОНТ ПАРЕТО")
	fmt.Printf(
		"%-6s %-22s %-12s %-14s %-15s\n", "ID", "Тип заполнения", "Заполнение", "Масса (г)", "Жесткость (Н/мм)")

	for _, result := range paretoFront {
		fmt.Printf("%-6d %-22s %-11d%% %-14.6f %-15.2f\n", result.ID, result.InfillPattern, result.InfillDensityPercent, result.Mass, result.Stiffness)
	}

	// Построение графика.
	err = internal.BuildParetoGraph(results, graphPath)

	if err != nil {
		log.Fatal(err)
	}
}
