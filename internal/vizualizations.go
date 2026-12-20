package internal

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
)

// BuildParetoGraph - Построение графика фронта Парето.
func BuildParetoGraph(results []OptimizationResult, outputPath string) error {

	if len(results) == 0 {
		return fmt.Errorf("error no data")
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755, ); err != nil {
		return err
	}

	// Создаем график.
	p := plot.New()

	p.Title.Text = "Многокритериальная оптимизация решётчатых структур"
	p.X.Label.Text = "Масса заполнения, г"
	p.Y.Label.Text = "Жёсткость, Н/мм"

	// Настройка шрифтов.
	p.Title.TextStyle.Font.Variant = "Sans"
	p.Title.TextStyle.Font.Size = vg.Points(18)
	p.X.Label.TextStyle.Font.Variant = "Sans"
	p.Y.Label.TextStyle.Font.Variant = "Sans"
	p.X.Label.TextStyle.Font.Size = vg.Points(14)
	p.Y.Label.TextStyle.Font.Size = vg.Points(14)

	// Добавляем сетку.
	grid := plotter.NewGrid()

	grid.Horizontal.Color = color.RGBA{R: 220, G: 220, B: 220, A: 255,}
	grid.Vertical.Color = grid.Horizontal.Color

	p.Add(grid)

	// Разделяем обычные и оптимальные решения.
	regularPoints := make(plotter.XYs, 0)
	paretoPoints := make(plotter.XYs, 0)

	for _, result := range results {
		point := plotter.XY{X: result.Mass, Y: result.Stiffness,}

		if result.IsPareto {
			paretoPoints = append(paretoPoints, point)
		} else {
			regularPoints = append(regularPoints, point)
		}
	}

	// Обычные решения.
	if len(regularPoints) > 0 {

		scatter, err := plotter.NewScatter(regularPoints)

		if err != nil {
			return err
		}

		scatter.GlyphStyle = draw.GlyphStyle{
			Color: color.RGBA{R: 100, G: 149, B: 237, A: 255,},
			Radius: vg.Points(3.5),
			Shape:  draw.CircleGlyph{},
		}

		p.Add(scatter)

		p.Legend.Add(
			fmt.Sprintf("Доминируемые решения (%d)", len(regularPoints), ),
			scatter,
		)
	}

	// Парето-оптимальные решения.
	if len(paretoPoints) > 0 {
		paretoScatter, err := plotter.NewScatter(
			paretoPoints,
		)
		if err != nil {
			return err
		}

		paretoScatter.GlyphStyle = draw.GlyphStyle{
			Color: color.RGBA{R: 220, G: 50, B: 50, A: 255},
			Radius: vg.Points(5),
			Shape:  draw.CircleGlyph{},
		}

		p.Add(paretoScatter)

		p.Legend.Add(
			fmt.Sprintf("Фронт Парето (%d)", len(paretoPoints), ),
			paretoScatter,
		)
	}

	// Расположение легенды.
	p.Legend.Top = true
	p.Legend.Left = true

	p.Legend.TextStyle.Font.Variant = "Sans"
	p.Legend.TextStyle.Font.Size = vg.Points(12)

	// Добавляем отступы.
	dx := p.X.Max - p.X.Min
	dy := p.Y.Max - p.Y.Min

	p.X.Min -= dx * 0.1
	p.X.Max += dx * 0.1

	p.Y.Min -= dy * 0.1
	p.Y.Max += dy * 0.2

	// Сохраняем график.
	return p.Save(12*vg.Inch, 7*vg.Inch, outputPath)
}
