package internal

import (
	"fmt"
	"math"
	"strings"

	"optimiztions/lesson/pkg/csv"
)

// CalculateInfillRatio - Перевод процентов заполнения в относительную долю материала
func CalculateInfillRatio(percent int) float64 {
	return float64(percent) / 100.0
}

// CalculateArea - Вычисление площади поперечного сечения: A = b * t
func CalculateArea(width, thickness float64) float64 {
	return width * thickness
}

// CalculateVolume - Вычисление полного объема участка: V = A * L
func CalculateVolume(area, length float64) float64 {
	return area * length
}

// CalculateMaterialVolume - Вычисление объема материала с учетом плотности заполнения: Vm = V * f
func CalculateMaterialVolume(volume float64, infillRatio float64) float64 {
	return volume * infillRatio
}

// CalculateCellWallWidth - Вычисление эквивалентной ширины ребра квадратной ячейки Grid: s = a * (1 - sqrt(1 - f))
func CalculateCellWallWidth(cellSize float64, infillRatio float64) float64 {
	return cellSize * (1 - math.Sqrt(1-infillRatio))
}

// CalculateMass - Первая целевая функция для минимизация массы: m = density * Vm / 1000
func CalculateMass(materialDensity float64, materialVolume float64) float64 {
	return materialDensity * materialVolume / 1000.0
	// Деление на 1000 необходимо для перевода мм³ в см³
}

/*
CalculateStiffness - Вторая целевая функция для максимизация жесткости: k = E * A / L

	E — модуль упругости, МПа.
	A — площадь поперечного сечения, мм².
	L — длина участка, мм.
*/
func CalculateStiffness(modulus float64, area float64, length float64) float64 {
	return modulus * area / length
}

func isPositive(value float64) bool {
	return value > 0 &&
		!math.IsNaN(value) &&
		!math.IsInf(value, 0)
}

// Processing - Выполнение расчета геометрических параметров и целевых функций для всех образцов.
func Processing(data []csv.PrintingDataDTO, params ModelParameters) ([]OptimizationResult, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("no params in dataset")
	}
	if !isPositive(params.Length) || !isPositive(params.MaterialDensity) || !isPositive(params.CellSize) {
		return nil, fmt.Errorf("error reading default params")
	}

	results := make([]OptimizationResult, 0, len(data))

	for _, item := range data {
		// Проверка исходных данных.
		if item.InfillDensityPercent <= 0 || item.InfillDensityPercent > 100 {
			return nil, fmt.Errorf("образец %d: некорректное заполнение", item.ID)
		}

		if !isPositive(item.Width) || !isPositive(item.Thickness) || !isPositive(item.Modulus) {
			return nil, fmt.Errorf("образец %d: некорректные размеры или модуль упругости", item.ID)
		}

		if !strings.EqualFold(item.Material, "PLA+") {
			return nil, fmt.Errorf("образец %d: модель настроена для PLA+", item.ID)
		}

		// Рассчитываем долю заполнения.
		infillRatio := CalculateInfillRatio(item.InfillDensityPercent)

		// Рассчитываем площадь сечения.
		area := CalculateArea(item.Width, item.Thickness)

		// Рассчитываем полный объем.
		volume := CalculateVolume(area, params.Length)

		// Рассчитываем объем материала с учетом заполнения
		materialVolume := CalculateMaterialVolume(volume, infillRatio)

		// Рассчитываем массу.
		mass := CalculateMass(params.MaterialDensity, materialVolume)

		// Рассчитываем жесткость.
		stiffness := CalculateStiffness(item.Modulus, area, params.Length)

		// Формируем результат.
		result := OptimizationResult{
			PrintingDataDTO: item,
			InfillRatio:     infillRatio,
			Area:            area,
			Volume:          volume,
			MaterialVolume:  materialVolume,
			Mass:            mass,
			Stiffness:       stiffness,
		}

		// Формула ширины ребра применима только к модели квадратной решетки Grid.
		if strings.EqualFold(item.InfillPattern, "Grid") {

			wallWidth := CalculateCellWallWidth(
				params.CellSize,
				infillRatio,
			)

			result.CellWallWidth = &wallWidth
		}

		results = append(results, result)
	}

	return results, nil
}
