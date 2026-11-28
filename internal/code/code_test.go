package code_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/boombuler/barcode/qr"

	"github.com/johnfercher/maroto/v2/pkg/consts/barcode"

	"github.com/johnfercher/maroto/v2/pkg/core/entity"

	"github.com/johnfercher/maroto/v2/internal/code"
	"github.com/johnfercher/maroto/v2/pkg/props"
	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	t.Parallel()
	t.Run("constructor", func(t *testing.T) {
		t.Parallel()
		// Act
		sut := code.New()

		// Assert
		assert.NotNil(t, sut)
		assert.Equal(t, "*code.Code", fmt.Sprintf("%T", sut))
	})
	t.Run("singleton is applied", func(t *testing.T) {
		t.Parallel()
		// Act
		sut1 := code.New()
		sut2 := code.New()

		// Assert
		assert.NotNil(t, sut1)
		assert.NotNil(t, sut2)
	})
}

func TestCode_GenDataMatrix(t *testing.T) {
	t.Parallel()
	t.Run("When cannot generate data matrix, should return error", func(t *testing.T) {
		t.Parallel()
		// Arrange
		sut := code.New()

		data := genStringWithLength(5000)

		// Act
		bytes, err := sut.GenDataMatrix(data)

		// Assert
		assert.NotNil(t, err)
		assert.Nil(t, bytes)
	})
	t.Run("When can generate data matrix, should return bytes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		sut := code.New()

		data := genStringWithLength(50)

		// Act
		bytes, err := sut.GenDataMatrix(data)

		// Assert
		assert.NotNil(t, bytes)
		assert.Nil(t, err)
	})
}

func TestCode_GenBar(t *testing.T) {
	t.Parallel()
	t.Run("When cannot generate bar code, should return error", func(t *testing.T) {
		t.Parallel()
		// Arrange
		sut := code.New()

		cell := &entity.Cell{
			X:      10,
			Y:      10,
			Width:  100,
			Height: 100,
		}

		prop := &props.Barcode{}
		prop.MakeValid()

		data := genStringWithLength(5000)

		// Act
		bytes, err := sut.GenBar(data, cell, prop)

		// Assert
		assert.NotNil(t, err)
		assert.Nil(t, bytes)
	})
	t.Run("When can generate bar code, should return bytes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		sut := code.New()

		cell := &entity.Cell{
			X:      10,
			Y:      10,
			Width:  100,
			Height: 100,
		}

		prop := &props.Barcode{}
		prop.MakeValid()

		data := genStringWithLength(60)

		// Act
		bytes, err := sut.GenBar(data, cell, prop)

		// Assert
		assert.NotNil(t, bytes)
		assert.Nil(t, err)
	})
	t.Run("When is ean and can generate bar code, should return bytes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		sut := code.New()

		cell := &entity.Cell{
			X:      10,
			Y:      10,
			Width:  100,
			Height: 100,
		}

		prop := &props.Barcode{
			Type: barcode.EAN,
		}
		prop.MakeValid()

		// Act
		bytes, err := sut.GenBar("123456789123", cell, prop)

		// Assert
		assert.NotNil(t, bytes)
		assert.Nil(t, err)
	})
}

func TestCode_GenQr(t *testing.T) {
	t.Parallel()
	t.Run("When cannot generate qr code, should return error", func(t *testing.T) {
		t.Parallel()
		// Arrange
		sut := code.New()

		data := genStringWithLength(5000)

		// Act
		bytes, err := sut.GenQr(data)

		// Assert
		assert.NotNil(t, err)
		assert.Nil(t, bytes)
	})
	t.Run("When can generate qr code, should return bytes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		sut := code.New()

		data := genStringWithLength(50)

		// Act
		bytes, err := sut.GenQr(data)

		// Assert
		assert.NotNil(t, bytes)
		assert.Nil(t, err)
	})
}

func TestCode_GenQr_Image(t *testing.T) {
	t.Parallel()
	t.Run("when a qr code is generated, should draw each module as a sharp square of pixels", func(t *testing.T) {
		t.Parallel()
		// Arrange
		const modulePixels = 10
		sut := code.New()

		data := genStringWithLength(50)
		modules, err := qr.Encode(data, qr.M, qr.Auto)
		assert.Nil(t, err)

		// Act
		img, err := sut.GenQr(data)

		// Assert
		assert.Nil(t, err)
		side := modules.Bounds().Dx() * modulePixels
		assert.Equal(t, float64(side), img.Dimensions.Width)
		assert.Equal(t, float64(side), img.Dimensions.Height)

		decoded, err := png.Decode(bytes.NewReader(img.Bytes))
		assert.Nil(t, err)
		assert.Equal(t, image.Rect(0, 0, side, side), decoded.Bounds())

		different := 0
		for y := range side {
			for x := range side {
				want := color.GrayModel.Convert(modules.At(x/modulePixels, y/modulePixels))
				if color.GrayModel.Convert(decoded.At(x, y)) != want {
					different++
				}
			}
		}
		assert.Equal(t, 0, different)
	})
}

func genStringWithLength(length int) string {
	var builder strings.Builder
	for i := 0; i < length; i++ {
		builder.WriteString("a")
	}
	return builder.String()
}
