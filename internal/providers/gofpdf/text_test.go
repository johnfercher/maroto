package gofpdf_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/johnfercher/maroto/v2/internal/providers/gofpdf"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/breakline"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontfamily"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/core/entity"
	"github.com/johnfercher/maroto/v2/pkg/props"

	"github.com/johnfercher/maroto/v2/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestNewText(t *testing.T) {
	t.Parallel()
	text := gofpdf.NewText(mocks.NewFpdf(t), mocks.NewMath(t), mocks.NewFont(t))

	assert.NotNil(t, text)
	assert.Equal(t, "*gofpdf.Text", fmt.Sprintf("%T", text))
}

func TestGetLinesHeight(t *testing.T) {
	t.Parallel()
	t.Run("when a text that occupies two lines is sent with EmptySpaceStrategy, should two is returned", func(t *testing.T) {
		t.Parallel()
		textProp := &props.Text{}
		textProp.MakeValid(&props.Font{Family: fontfamily.Arial, Size: 10, Style: fontstyle.Normal})

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(textProp.Family, textProp.Style, textProp.Size)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		pdf.EXPECT().GetStringWidth("text").Return(5.0)  // First token just returns text
		pdf.EXPECT().GetStringWidth(" text").Return(6.0) // subsequent tokens return leading space

		text := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		height := text.GetLinesQuantity("text text text text", textProp, 11)

		assert.Equal(t, 2, height)
	})

	t.Run("When a text that occupies two lines is sent with EmptySpaceStrategy, should two is returned", func(t *testing.T) {
		t.Parallel()
		textProp := &props.Text{BreakLineStrategy: breakline.DashStrategy}
		textProp.MakeValid(&props.Font{Family: fontfamily.Arial, Size: 10, Style: fontstyle.Normal})

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(textProp.Family, textProp.Style, textProp.Size)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().GetStringWidth("t").Return(1)
		pdf.EXPECT().GetStringWidth(" ").Return(1)
		pdf.EXPECT().GetStringWidth(" - ").Return(1)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })

		text := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		height := text.GetLinesQuantity("tttt tttt tttt tttt", textProp, 11)

		assert.Equal(t, 2, height)
	})
}

func TestText_Add(t *testing.T) {
	t.Parallel()
	t.Run("when single line with left align and no color and no hyperlink, should render text once", func(t *testing.T) {
		t.Parallel()
		// Arrange
		cell := &entity.Cell{X: 0, Y: 0, Width: 100, Height: 50}
		originalColor := &props.Color{Red: 0, Green: 0, Blue: 0}
		textProp := &props.Text{
			Family: fontfamily.Arial,
			Style:  fontstyle.Normal,
			Size:   10,
			Align:  align.Left,
			Top:    0,
			Left:   0,
			Right:  0,
		}

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(fontfamily.Arial, fontstyle.Normal, 10.0)
		font.EXPECT().GetHeight(fontfamily.Arial, fontstyle.Normal, 10.0).Return(5.0)
		font.EXPECT().GetColor().Return(originalColor)
		font.EXPECT().SetColor(originalColor)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		pdf.EXPECT().GetStringWidth("hello").Return(20.0)
		pdf.EXPECT().GetMargins().Return(0.0, 0.0, 0.0, 0.0)
		// x = cell.X + Left = 0, y = cell.Y + Top + fontHeight = 5
		// Text(x + left_margin, y + top_margin, text) = Text(0, 5, "hello")
		pdf.EXPECT().Text(0.0, 5.0, "hello")

		sut := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		// Act
		sut.Add("hello", cell, textProp)
	})
	t.Run("when single line with left align and color is set, should apply color and restore original", func(t *testing.T) {
		t.Parallel()
		// Arrange
		cell := &entity.Cell{X: 0, Y: 0, Width: 100, Height: 50}
		originalColor := &props.Color{Red: 0, Green: 0, Blue: 0}
		customColor := &props.Color{Red: 200, Green: 100, Blue: 50}
		textProp := &props.Text{
			Family: fontfamily.Arial,
			Style:  fontstyle.Normal,
			Size:   10,
			Align:  align.Left,
			Color:  customColor,
		}

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(fontfamily.Arial, fontstyle.Normal, 10.0)
		font.EXPECT().GetHeight(fontfamily.Arial, fontstyle.Normal, 10.0).Return(5.0)
		font.EXPECT().GetColor().Return(originalColor)
		font.EXPECT().SetColor(customColor)
		font.EXPECT().SetColor(originalColor)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		pdf.EXPECT().GetStringWidth("hello").Return(20.0)
		pdf.EXPECT().GetMargins().Return(0.0, 0.0, 0.0, 0.0)
		pdf.EXPECT().Text(0.0, 5.0, "hello")

		sut := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		// Act
		sut.Add("hello", cell, textProp)
	})
	t.Run("when single line with left align and hyperlink is set, should apply blue color and render link", func(t *testing.T) {
		t.Parallel()
		// Arrange
		cell := &entity.Cell{X: 0, Y: 0, Width: 100, Height: 50}
		originalColor := &props.Color{Red: 0, Green: 0, Blue: 0}
		url := "https://example.com"
		textProp := &props.Text{
			Family:    fontfamily.Arial,
			Style:     fontstyle.Normal,
			Size:      10,
			Align:     align.Left,
			Hyperlink: &url,
		}

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(fontfamily.Arial, fontstyle.Normal, 10.0)
		font.EXPECT().GetHeight(fontfamily.Arial, fontstyle.Normal, 10.0).Return(5.0)
		font.EXPECT().GetColor().Return(originalColor)
		font.EXPECT().SetColor(&props.BlueColor)
		font.EXPECT().SetColor(originalColor)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		pdf.EXPECT().GetStringWidth("hello").Return(20.0)
		pdf.EXPECT().GetMargins().Return(0.0, 0.0, 0.0, 0.0)
		pdf.EXPECT().Text(0.0, 5.0, "hello")
		// LinkString(x+left, y+top-fontHeight, textWidth, fontHeight, url) = LinkString(0, 5-5, 20, 5, url)
		pdf.EXPECT().LinkString(0.0, 0.0, 20.0, 5.0, url)

		sut := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		// Act
		sut.Add("hello", cell, textProp)
	})
	t.Run("when single line with right align, should offset text by full remaining width", func(t *testing.T) {
		t.Parallel()
		// Arrange
		cell := &entity.Cell{X: 0, Y: 0, Width: 100, Height: 50}
		originalColor := &props.Color{Red: 0, Green: 0, Blue: 0}
		textProp := &props.Text{
			Family: fontfamily.Arial,
			Style:  fontstyle.Normal,
			Size:   10,
			Align:  align.Right,
		}

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(fontfamily.Arial, fontstyle.Normal, 10.0)
		font.EXPECT().GetHeight(fontfamily.Arial, fontstyle.Normal, 10.0).Return(5.0)
		font.EXPECT().GetColor().Return(originalColor)
		font.EXPECT().SetColor(originalColor)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		pdf.EXPECT().GetStringWidth("hello").Return(20.0)
		pdf.EXPECT().GetMargins().Return(0.0, 0.0, 0.0, 0.0)
		// dx = (colWidth - textWidth) / 1 = (100 - 20) / 1 = 80
		// Text(dx + xColOffset + left, yColOffset + top, text) = Text(80, 5, "hello")
		pdf.EXPECT().Text(80.0, 5.0, "hello")

		sut := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		// Act
		sut.Add("hello", cell, textProp)
	})
	t.Run("when single line with center align, should offset text by half remaining width", func(t *testing.T) {
		t.Parallel()
		// Arrange
		cell := &entity.Cell{X: 0, Y: 0, Width: 100, Height: 50}
		originalColor := &props.Color{Red: 0, Green: 0, Blue: 0}
		textProp := &props.Text{
			Family: fontfamily.Arial,
			Style:  fontstyle.Normal,
			Size:   10,
			Align:  align.Center,
		}

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(fontfamily.Arial, fontstyle.Normal, 10.0)
		font.EXPECT().GetHeight(fontfamily.Arial, fontstyle.Normal, 10.0).Return(5.0)
		font.EXPECT().GetColor().Return(originalColor)
		font.EXPECT().SetColor(originalColor)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		pdf.EXPECT().GetStringWidth("hello").Return(20.0)
		pdf.EXPECT().GetMargins().Return(0.0, 0.0, 0.0, 0.0)
		// dx = (colWidth - textWidth) / 2 = (100 - 20) / 2 = 40
		// Text(dx + xColOffset + left, yColOffset + top, text) = Text(40, 5, "hello")
		pdf.EXPECT().Text(40.0, 5.0, "hello")

		sut := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		// Act
		sut.Add("hello", cell, textProp)
	})
	t.Run("when single line with justify align, should render each word at calculated position", func(t *testing.T) {
		t.Parallel()
		// Arrange
		cell := &entity.Cell{X: 0, Y: 0, Width: 100, Height: 50}
		originalColor := &props.Color{Red: 0, Green: 0, Blue: 0}
		textProp := &props.Text{
			Family: fontfamily.Arial,
			Style:  fontstyle.Normal,
			Size:   10,
			Align:  align.Justify,
		}

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(fontfamily.Arial, fontstyle.Normal, 10.0)
		font.EXPECT().GetHeight(fontfamily.Arial, fontstyle.Normal, 10.0).Return(5.0)
		font.EXPECT().GetColor().Return(originalColor)
		font.EXPECT().SetColor(originalColor)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		// initial width check in Add: fits in 100
		pdf.EXPECT().GetStringWidth("hello world").Return(30.0)
		pdf.EXPECT().GetMargins().Return(0.0, 0.0, 0.0, 0.0)
		// addLine justify: textNotSpaces="helloworld", GetStringWidth("helloworld")=25
		// defaultSpaceWidth=GetStringWidth(" ")=3
		// spaceWidth=(100-25)/1=75
		// word "hello": Text(0, 5, "hello"), finishX=0+10=10, x=10+75=85
		// word "world": Text(85, 5, "world")
		pdf.EXPECT().GetStringWidth("helloworld").Return(25.0)
		pdf.EXPECT().GetStringWidth(" ").Return(3.0)
		pdf.EXPECT().GetStringWidth("hello").Return(10.0)
		pdf.EXPECT().GetStringWidth("world").Return(15.0)
		pdf.EXPECT().Text(0.0, 5.0, "hello")
		pdf.EXPECT().Text(85.0, 5.0, "world")

		sut := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		// Act
		sut.Add("hello world", cell, textProp)
	})
	t.Run("when text exceeds cell width with empty space strategy, should split into multiple lines", func(t *testing.T) {
		t.Parallel()
		// Arrange
		cell := &entity.Cell{X: 0, Y: 0, Width: 40, Height: 100}
		originalColor := &props.Color{Red: 0, Green: 0, Blue: 0}
		textProp := &props.Text{
			Family:            fontfamily.Arial,
			Style:             fontstyle.Normal,
			Size:              10,
			Align:             align.Left,
			BreakLineStrategy: breakline.EmptySpaceStrategy,
		}

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(fontfamily.Arial, fontstyle.Normal, 10.0)
		font.EXPECT().GetHeight(fontfamily.Arial, fontstyle.Normal, 10.0).Return(5.0)
		font.EXPECT().GetColor().Return(originalColor)
		font.EXPECT().SetColor(originalColor)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		// full text does not fit in width=40
		pdf.EXPECT().GetStringWidth("word1 word2").Return(60.0)
		// getLinesBreakingLineFromSpace: "word1" fits, " word2" doesn't → new line
		pdf.EXPECT().GetStringWidth("word1").Return(25.0)
		pdf.EXPECT().GetStringWidth(" word2").Return(30.0)
		pdf.EXPECT().GetStringWidth("word2").Return(25.0)
		// addLine margins and height (called once per line)
		pdf.EXPECT().GetMargins().Return(0.0, 0.0, 0.0, 0.0)
		// line 0: y = 0 + fontHeight(5) + index(0)*5 = 5
		pdf.EXPECT().Text(0.0, 5.0, "word1")
		// line 1: y = 5 + 1*5 = 10
		pdf.EXPECT().Text(0.0, 10.0, "word2")

		sut := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		// Act
		sut.Add("word1 word2", cell, textProp)
	})
	t.Run("when text exceeds cell width with dash strategy, should split into lines with dashes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		cell := &entity.Cell{X: 0, Y: 0, Width: 8, Height: 100}
		originalColor := &props.Color{Red: 0, Green: 0, Blue: 0}
		textProp := &props.Text{
			Family:            fontfamily.Arial,
			Style:             fontstyle.Normal,
			Size:              10,
			Align:             align.Left,
			BreakLineStrategy: breakline.DashStrategy,
		}

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(fontfamily.Arial, fontstyle.Normal, 10.0)
		font.EXPECT().GetHeight(fontfamily.Arial, fontstyle.Normal, 10.0).Return(5.0)
		font.EXPECT().GetColor().Return(originalColor)
		font.EXPECT().SetColor(originalColor)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		// full text "ab" does not fit in width=8
		pdf.EXPECT().GetStringWidth("ab").Return(12.0)
		// getLinesBreakingLineWithDash: dashSize=2
		// 'a': 0+2 > 8-2=6? No. width("a")=5. content="a", size=5
		// 'b': 5+2=7 > 6? Yes. content="a-", lines=["a-"]. width("b")=5. content="b", size=5
		// end: lines=["a-","b"]
		pdf.EXPECT().GetStringWidth(" - ").Return(2.0)
		pdf.EXPECT().GetStringWidth("a").Return(5.0)
		pdf.EXPECT().GetStringWidth("b").Return(5.0)
		// addLine per line: lineWidth from loop
		pdf.EXPECT().GetStringWidth("a-").Return(6.0)
		pdf.EXPECT().GetMargins().Return(0.0, 0.0, 0.0, 0.0)
		// line 0: y = 0 + 5 + 0*5 = 5
		pdf.EXPECT().Text(0.0, 5.0, "a-")
		// line 1: y = 5 + 1*5 = 10
		pdf.EXPECT().Text(0.0, 10.0, "b")

		sut := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		// Act
		sut.Add("ab", cell, textProp)
	})
	t.Run("when top exceeds cell height, should clamp top to cell height", func(t *testing.T) {
		t.Parallel()
		// Arrange
		cell := &entity.Cell{X: 0, Y: 0, Width: 100, Height: 50}
		originalColor := &props.Color{Red: 0, Green: 0, Blue: 0}
		textProp := &props.Text{
			Family: fontfamily.Arial,
			Style:  fontstyle.Normal,
			Size:   10,
			Align:  align.Left,
			Top:    100, // exceeds cell.Height=50, gets clamped to 50
		}

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(fontfamily.Arial, fontstyle.Normal, 10.0)
		font.EXPECT().GetHeight(fontfamily.Arial, fontstyle.Normal, 10.0).Return(5.0)
		font.EXPECT().GetColor().Return(originalColor)
		font.EXPECT().SetColor(originalColor)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		pdf.EXPECT().GetStringWidth("hi").Return(5.0)
		pdf.EXPECT().GetMargins().Return(0.0, 0.0, 0.0, 0.0)
		// top clamped to 50: y = cell.Y + 50 + fontHeight = 0 + 50 + 5 = 55
		pdf.EXPECT().Text(0.0, 55.0, "hi")

		sut := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		// Act
		sut.Add("hi", cell, textProp)
	})
	t.Run("when left exceeds cell width, should clamp left to cell width", func(t *testing.T) {
		t.Parallel()
		// Arrange
		cell := &entity.Cell{X: 0, Y: 0, Width: 100, Height: 50}
		originalColor := &props.Color{Red: 0, Green: 0, Blue: 0}
		textProp := &props.Text{
			Family: fontfamily.Arial,
			Style:  fontstyle.Normal,
			Size:   10,
			Align:  align.Left,
			Left:   150, // exceeds cell.Width=100, gets clamped to 100
		}

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(fontfamily.Arial, fontstyle.Normal, 10.0)
		font.EXPECT().GetHeight(fontfamily.Arial, fontstyle.Normal, 10.0).Return(5.0)
		font.EXPECT().GetColor().Return(originalColor)
		font.EXPECT().SetColor(originalColor)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		// left clamped to 100, right=0 → width = 100-100-0 = 0
		// x = 0 + 100 = 100
		// GetStringWidth("") = 0 ≤ 0 → single line
		pdf.EXPECT().GetStringWidth("").Return(0.0)
		pdf.EXPECT().GetMargins().Return(0.0, 0.0, 0.0, 0.0)
		// Text(x + left_margin, y + top_margin) = Text(100, 5, "")
		pdf.EXPECT().Text(100.0, 5.0, "")

		sut := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		// Act
		sut.Add("", cell, textProp)
	})
	t.Run("when right exceeds cell width, should clamp right to cell width", func(t *testing.T) {
		t.Parallel()
		// Arrange
		cell := &entity.Cell{X: 0, Y: 0, Width: 100, Height: 50}
		originalColor := &props.Color{Red: 0, Green: 0, Blue: 0}
		textProp := &props.Text{
			Family: fontfamily.Arial,
			Style:  fontstyle.Normal,
			Size:   10,
			Align:  align.Left,
			Right:  150, // exceeds cell.Width=100, gets clamped to 100
		}

		font := mocks.NewFont(t)
		font.EXPECT().SetFont(fontfamily.Arial, fontstyle.Normal, 10.0)
		font.EXPECT().GetHeight(fontfamily.Arial, fontstyle.Normal, 10.0).Return(5.0)
		font.EXPECT().GetColor().Return(originalColor)
		font.EXPECT().SetColor(originalColor)

		pdf := mocks.NewFpdf(t)
		pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(func(s string) string { return s })
		// right clamped to 100, left=0 → width = 100-0-100 = 0
		// x = 0 + 0 = 0
		// GetStringWidth("") = 0 ≤ 0 → single line
		pdf.EXPECT().GetStringWidth("").Return(0.0)
		pdf.EXPECT().GetMargins().Return(0.0, 0.0, 0.0, 0.0)
		pdf.EXPECT().Text(0.0, 5.0, "")

		sut := gofpdf.NewText(pdf, mocks.NewMath(t), font)

		// Act
		sut.Add("", cell, textProp)
	})
}

// newBreakLineText returns a Text whose font makes every byte one unit wide, the props for the
// strategy, and the lines it draws.
func newBreakLineText(t *testing.T, strategy breakline.Strategy, translator func(string) string) (*gofpdf.Text, *props.Text, *[]string) {
	t.Helper()

	textProp := &props.Text{BreakLineStrategy: strategy}
	textProp.MakeValid(&props.Font{Family: fontfamily.Arial, Size: 10, Style: fontstyle.Normal})

	font := mocks.NewFont(t)
	font.EXPECT().SetFont(textProp.Family, textProp.Style, textProp.Size)
	font.EXPECT().GetHeight(textProp.Family, textProp.Style, textProp.Size).Return(1).Maybe()
	font.EXPECT().GetColor().Return(&props.Color{}).Maybe()
	font.EXPECT().SetColor(mock.Anything).Maybe()

	drawn := []string{}
	pdf := mocks.NewFpdf(t)
	pdf.EXPECT().UnicodeTranslatorFromDescriptor("").Return(translator)
	pdf.EXPECT().GetStringWidth(mock.Anything).RunAndReturn(func(s string) float64 {
		return float64(len(s))
	})
	pdf.EXPECT().GetMargins().Return(0, 0, 0, 0).Maybe()
	pdf.EXPECT().Text(mock.Anything, mock.Anything, mock.Anything).Run(func(_ float64, _ float64, line string) {
		drawn = append(drawn, line)
	}).Maybe()

	return gofpdf.NewText(pdf, mocks.NewMath(t), font), textProp, &drawn
}

func TestText_BreakWordStrategy(t *testing.T) {
	t.Parallel()
	identity := func(s string) string { return s }

	t.Run("when the strategy is EmptySpaceStrategy and a word is wider than the column, should keep the word whole", func(t *testing.T) {
		t.Parallel()
		sut, textProp, drawn := newBreakLineText(t, breakline.EmptySpaceStrategy, identity)

		lines := sut.GetLinesQuantity("ab cdefghi j", textProp, 5)
		sut.Add("ab cdefghi j", &entity.Cell{Width: 5, Height: 10}, textProp)

		assert.Equal(t, 3, lines)
		assert.Equal(t, []string{"ab", "cdefghi", "j"}, *drawn)
	})
	t.Run("when a word is wider than the column, should cut it where it stops fitting, without a dash", func(t *testing.T) {
		t.Parallel()
		sut, textProp, drawn := newBreakLineText(t, breakline.BreakWordStrategy, identity)

		lines := sut.GetLinesQuantity("aaaaaaaaaa", textProp, 4)
		sut.Add("aaaaaaaaaa", &entity.Cell{Width: 4, Height: 10}, textProp)

		assert.Equal(t, 3, lines)
		assert.Equal(t, []string{"aaaa", "aaaa", "aa"}, *drawn)
	})
	t.Run("when every word fits the column, should break at the spaces only", func(t *testing.T) {
		t.Parallel()
		sut, textProp, drawn := newBreakLineText(t, breakline.BreakWordStrategy, identity)

		lines := sut.GetLinesQuantity("ab cde fg", textProp, 5)
		sut.Add("ab cde fg", &entity.Cell{Width: 5, Height: 10}, textProp)

		assert.Equal(t, 3, lines)
		assert.Equal(t, []string{"ab", "cde", "fg"}, *drawn)
	})
	t.Run("when the last piece of a cut word leaves room, should continue the line with the next word", func(t *testing.T) {
		t.Parallel()
		sut, textProp, drawn := newBreakLineText(t, breakline.BreakWordStrategy, identity)

		lines := sut.GetLinesQuantity("ab cdefghi j", textProp, 5)
		sut.Add("ab cdefghi j", &entity.Cell{Width: 5, Height: 10}, textProp)

		assert.Equal(t, 3, lines)
		assert.Equal(t, []string{"ab", "cdefg", "hi j"}, *drawn)
	})
	t.Run("when the column is narrower than one character, should put one character per line", func(t *testing.T) {
		t.Parallel()
		sut, textProp, drawn := newBreakLineText(t, breakline.BreakWordStrategy, identity)

		lines := sut.GetLinesQuantity("abc", textProp, 0.5)
		sut.Add("abc", &entity.Cell{Width: 0.5, Height: 10}, textProp)

		assert.Equal(t, 3, lines)
		assert.Equal(t, []string{"a", "b", "c"}, *drawn)
	})
	t.Run("when the text was translated to a single-byte encoding, should keep its bytes", func(t *testing.T) {
		t.Parallel()
		// The core fonts draw cp1252, where the letter e with an acute accent is the single byte 0xE9.
		cp1252 := func(s string) string { return strings.ReplaceAll(s, "é", "\xe9") }
		sut, textProp, drawn := newBreakLineText(t, breakline.BreakWordStrategy, cp1252)

		lines := sut.GetLinesQuantity("cafécafé", textProp, 4)
		sut.Add("cafécafé", &entity.Cell{Width: 4, Height: 10}, textProp)

		assert.Equal(t, 2, lines)
		assert.Equal(t, []string{"caf\xe9", "caf\xe9"}, *drawn)
	})
	t.Run("when the text has characters of more than one byte, should cut between characters", func(t *testing.T) {
		t.Parallel()
		sut, textProp, drawn := newBreakLineText(t, breakline.BreakWordStrategy, identity)

		lines := sut.GetLinesQuantity("ééééé", textProp, 4)
		sut.Add("ééééé", &entity.Cell{Width: 4, Height: 10}, textProp)

		assert.Equal(t, 3, lines)
		assert.Equal(t, []string{"éé", "éé", "é"}, *drawn)
	})
}
