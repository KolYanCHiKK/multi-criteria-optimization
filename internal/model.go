package internal

import "optimiztions/lesson/pkg/csv"

/*

ЗАДАЧА:
Спроектировать параметры ячейки решетчатой структуры,
максимизируя жесткость и минимизируя массу.

Критерии оптимизации:

1. Масса конструкции -> MIN
2. Жесткость конструкции -> MAX

*/

// ModelParameters - Постоянные параметры модели
type ModelParameters struct {
	MaterialDensity float64 // Плотность материала, г/см³
	Length          float64 // Длина образца, мм
	CellSize        float64 // Шаг квадратной ячейки, мм
}

// DefaultParameters - Исходные параметры модели, которые определены справочно
func DefaultParameters() ModelParameters {
	return ModelParameters{
		MaterialDensity: 1.24,
		Length:          25.0,
		CellSize:        3.0,
	}
}

// OptimizationResult - Результат расчета одного образца
type OptimizationResult struct {
	csv.PrintingDataDTO

	InfillRatio float64 // Доля заполнения
	Area        float64 // Площадь сечения, мм²
	Volume      float64 // Полный объем, мм³

	MaterialVolume float64  // Объем материала, мм³
	CellWallWidth  *float64 // Ширина ребра Grid, мм

	Mass      float64 // Масса заполнения, г
	Stiffness float64 // Жесткость, Н/мм

	IsPareto bool // Принадлежность фронту Парето
}
