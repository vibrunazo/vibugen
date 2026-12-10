package main

import (
	_ "embed"
)

type Texture interface {
	SetData(data []byte)
	SetSubData(data []byte, x, y, width, height, stride int32)
	SetDataG(data []byte, mag, min, ws, wt TextureSamplingParam)
	SetPixelData(data []float32)
	IsValid() bool
	GetWidth() int32
	GetHeight() int32
	CopyData(src *Texture)
}

type TextureSamplingParam int
