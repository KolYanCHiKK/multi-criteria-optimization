package internal


import (
"fmt"
"sort"

"github.com/gkoos/skyline/skyline"
)

/*
Целевые функции:
	f1(x) = Mass -> MIN
	f2(x) = Stiffness -> MAX
*/

// ParetoOptimization - Определение принадлежность каждого образца фронту Парето.
func ParetoOptimization(results []OptimizationResult) error {
	if len(results) == 0 {
		return fmt.Errorf("missing optimization data")
	}

	// Формируем пространство критериев. Каждая точка содержит два значения: [масса, жесткость]
	points := make([]skyline.Point, len(results))

	for i, result := range results {
		points[i] = skyline.Point{result.Mass, result.Stiffness}
	}

	// Названия критериев.
	dimensions := []string{"mass", "stiffness"}

	// Направления оптимизации.
	preferences := skyline.Preference{
		skyline.Min, // Минимизируем массу.
		skyline.Max, // Максимизируем жесткость.
	}

	// Выполняем многокритериальную оптимизацию
	paretoPoints, err := skyline.Skyline(points, dimensions, preferences, "bnl")

	if err != nil {
		return fmt.Errorf("error searching Pareto front: %w", err)
	}

	// Сохраняем координаты найденных решений.
	paretoMap := make(map[[2]float64]bool, len(paretoPoints), )

	for _, point := range paretoPoints {
		key := [2]float64{point[0], point[1],}
		paretoMap[key] = true
	}

	// Отмечаем найденные решения в исходном массиве.
	for i, result := range results {
		key := [2]float64{result.Mass, result.Stiffness,}
		results[i].IsPareto = paretoMap[key]
	}

	return nil
}

// GetParetoFront -  Возвращение только Парето-оптимальные решения.
func GetParetoFront(results []OptimizationResult) []OptimizationResult {
	paretoFront := make([]OptimizationResult, 0)

	for _, result := range results {
		if result.IsPareto {
			paretoFront = append(paretoFront, result)
		}
	}

	// Сортируем по возрастанию массы.
	sort.Slice(paretoFront, func(i, j int) bool {
		return paretoFront[i].Mass < paretoFront[j].Mass
	})

	return paretoFront
}
