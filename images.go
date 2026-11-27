package main

import (
	"image"
	"image/color"

	"github.com/fogleman/gg"
)

const (
	cellSize        = sWidth / 3
	symbolMargin    = 7
	symbolSize      = cellSize - 2*symbolMargin
	boardLineWidth  = 14
	circleLineWidth = 26
	crossLineWidth  = 30
)

var (
	boardColor  color.Color = color.White
	symbolColor color.Color = color.White
)

func generateBoard(size int, lineWidth float64, c color.Color) image.Image {
	dc := gg.NewContext(size, size)
	dc.SetColor(c)
	dc.SetLineWidth(lineWidth)
	dc.SetLineCapButt()
	cell := float64(size) / 3
	for i := 1; i < 3; i++ {
		pos := cell * float64(i)
		dc.DrawLine(pos, 0, pos, float64(size))
		dc.DrawLine(0, pos, float64(size), pos)
	}
	dc.Stroke()
	return dc.Image()
}

func generateCircle(size int, lineWidth float64, c color.Color) image.Image {
	dc := gg.NewContext(size, size)
	dc.SetColor(c)
	dc.SetLineWidth(lineWidth)
	center := float64(size) / 2
	dc.DrawCircle(center, center, center-lineWidth/2)
	dc.Stroke()
	return dc.Image()
}

func generateCross(size int, lineWidth float64, c color.Color) image.Image {
	dc := gg.NewContext(size, size)
	dc.SetColor(c)
	dc.SetLineWidth(lineWidth)
	dc.SetLineCapSquare()
	s := float64(size)
	dc.DrawLine(0, 0, s, s)
	dc.DrawLine(s, 0, 0, s)
	dc.Stroke()
	return dc.Image()
}
