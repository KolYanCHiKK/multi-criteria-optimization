package csv

type PrintingDataDTO struct {
	ID                   int     `csv:"Номер образца"`
	PrinterType          string  `csv:"Тип принтера"`
	Material             string  `csv:"Материал"`
	LayerThickness       float64 `csv:"Толщина слоя (мм)"`
	InfillDensityPercent int     `csv:"Плотность заполнения (%)"`
	InfillPattern        string  `csv:"Рисунок заполнения"`
	Speed                int     `csv:"Скорость печати (мм/с)"`
	RoughnessAVG         float64 `csv:"Средняя шероховатость (мкм)"`
	HardnessAVG          float64 `csv:"Средняя твёрдость по Шору (шкала D)"`
	PeakLoad             float64 `csv:"Максимальная нагрузка (Н)"`
	PeakStress           float64 `csv:"Максимальное напряжение (кПа)"`
	StrainAtBreak        float64 `csv:"Относительная деформация при разрыве (мм/мм)"`
	Modulus              float64 `csv:"Модуль упругости (МПа)"`
	Width                float64 `csv:"Ширина образца (мм)"`
	Thickness            float64 `csv:"Толщина образца (мм)"`
}
