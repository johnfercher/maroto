package maroto_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/johnfercher/go-tree/node"
	"github.com/stretchr/testify/assert"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	"github.com/johnfercher/maroto/v2/pkg/components/page"
	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/pagesize"
	"github.com/johnfercher/maroto/v2/pkg/core"
	"github.com/johnfercher/maroto/v2/pkg/core/entity"
	"github.com/johnfercher/maroto/v2/pkg/props"
)

// A 20 mm page with no margins, so the arithmetic in the boundary tests is plain.
func smallPageConfig() *entity.Config {
	return config.NewBuilder().
		WithDimensions(20, 20).
		WithTopMargin(0).
		WithBottomMargin(0).
		WithLeftMargin(0).
		WithRightMargin(0).
		Build()
}

func TestMaroto_MeasureRows(t *testing.T) {
	t.Parallel()
	t.Run("when fixed rows are sent, should return the sum of their heights", func(t *testing.T) {
		t.Parallel()
		sut := maroto.New()

		height := sut.MeasureRows(row.New(10).Add(col.New(12)), row.New(2.5).Add(col.New(12)))

		assert.Equal(t, 12.5, height)
	})
	t.Run("when an auto row is sent, should return the height it takes once added", func(t *testing.T) {
		t.Parallel()
		sut := maroto.New()
		measured := row.New().Add(text.NewCol(4, strings.Repeat("word ", 20)))
		added := row.New().Add(text.NewCol(4, strings.Repeat("word ", 20)))

		height := sut.MeasureRows(measured)
		sut.AddRows(added)

		assert.Greater(t, height, 0.0)
		assert.Equal(t, added.GetStructure().GetData().Value, height)
	})
	t.Run("when rows are measured, should not add them to the document", func(t *testing.T) {
		t.Parallel()
		measured := maroto.New(smallPageConfig())
		untouched := maroto.New(smallPageConfig())

		measured.MeasureRows(row.New(15).Add(col.New(12)), row.New(15).Add(col.New(12)))

		assert.Equal(t, rowCounts(untouched.GetStructure()), rowCounts(measured.GetStructure()))
	})
}

func TestMaroto_Fits(t *testing.T) {
	t.Parallel()
	t.Run("when the rows end inside the page, should return true", func(t *testing.T) {
		t.Parallel()
		sut := maroto.New(smallPageConfig())
		sut.AddRow(19)

		assert.True(t, sut.Fits(row.New(0.5)))
	})
	t.Run("when the rows would fill the page exactly, should return true", func(t *testing.T) {
		t.Parallel()
		sut := maroto.New(smallPageConfig())
		sut.AddRow(19)

		assert.True(t, sut.Fits(row.New(1)))
	})
	t.Run("when the rows would end past the page, should return false", func(t *testing.T) {
		t.Parallel()
		sut := maroto.New(smallPageConfig())
		sut.AddRow(19)

		assert.False(t, sut.Fits(row.New(1.5)))
	})
	t.Run("when the rows fit one by one but not together, should return false", func(t *testing.T) {
		t.Parallel()
		sut := maroto.New(smallPageConfig())

		assert.True(t, sut.Fits(row.New(15)))
		assert.False(t, sut.Fits(row.New(15), row.New(15)))
	})
	t.Run("when a footer is registered, should count it", func(t *testing.T) {
		t.Parallel()
		sut := maroto.New(smallPageConfig())
		_ = sut.RegisterFooter(row.New(5))
		sut.AddRow(10)

		assert.True(t, sut.Fits(row.New(5)))
		assert.False(t, sut.Fits(row.New(5.5)))
	})
	t.Run("when rows are checked, should not add them to the document", func(t *testing.T) {
		t.Parallel()
		checked := maroto.New(smallPageConfig())
		untouched := maroto.New(smallPageConfig())

		checked.Fits(row.New(15).Add(col.New(12)), row.New(15).Add(col.New(12)))

		assert.Equal(t, rowCounts(untouched.GetStructure()), rowCounts(checked.GetStructure()))
	})
}

func TestMaroto_FitsNewPage(t *testing.T) {
	t.Parallel()
	t.Run("when there is no header, should offer the whole page", func(t *testing.T) {
		t.Parallel()
		sut := maroto.New(smallPageConfig())
		sut.AddRow(19)

		assert.True(t, sut.FitsNewPage(row.New(20)))
		assert.False(t, sut.FitsNewPage(row.New(20.5)))
	})
	t.Run("when a header and a footer are registered, should offer the space between them", func(t *testing.T) {
		t.Parallel()
		sut := maroto.New(smallPageConfig())
		_ = sut.RegisterHeader(row.New(5))
		_ = sut.RegisterFooter(row.New(3))
		sut.AddRow(10)

		assert.True(t, sut.FitsNewPage(row.New(12)))
		assert.False(t, sut.FitsNewPage(row.New(12.5)))
	})
	t.Run("when the current page is new, should agree with Fits", func(t *testing.T) {
		t.Parallel()
		sut := maroto.New(smallPageConfig())
		_ = sut.RegisterHeader(row.New(5))
		sut.AddRow(10)
		sut.AddPages(page.New())

		for _, height := range []float64{1, 15, 15.5, 16} {
			r := row.New(height)
			assert.Equal(t, sut.FitsNewPage(r), sut.Fits(r), "height %v", height)
		}
	})
}

// TestMaroto_FitsAgreesWithAddRows adds random auto and fixed rows to long documents with a
// header and a footer. Before each row it asks Fits and FitsNewPage, then checks that every
// row landed on the page the two methods said it would.
func TestMaroto_FitsAgreesWithAddRows(t *testing.T) {
	t.Parallel()
	const headerRows = 1
	const footerRows = 1

	for seed := int64(1); seed <= 20; seed++ {
		t.Run(fmt.Sprintf("when rows are random with seed %d, should put each row where Fits said", seed), func(t *testing.T) {
			t.Parallel()
			sut, pages := buildLongDocument(t, seed)

			counts := rowCounts(sut.GetStructure())

			assert.Equal(t, len(pages), len(counts))
			for i := range min(len(pages), len(counts)) {
				// Each page also holds the header, the filler row and the footer.
				assert.Equal(t, pages[i], counts[i]-headerRows-1-footerRows, "page %d", i+1)
			}
		})
	}
}

// buildLongDocument returns the document and the number of content rows Fits and FitsNewPage
// predicted for each page.
func buildLongDocument(t *testing.T, seed int64) (core.Maroto, []int) {
	t.Helper()
	rng := rand.New(rand.NewSource(seed)) //nolint:gosec // a fixed seed keeps the test repeatable
	sut := maroto.New(config.NewBuilder().
		WithPageSize(pagesize.A4).
		WithTopMargin(15).
		WithLeftMargin(15).
		WithRightMargin(15).
		WithBottomMargin(10).
		Build())
	_ = sut.RegisterHeader(row.New(30).Add(col.New(12)))
	_ = sut.RegisterFooter(row.New(12).Add(col.New(12)))

	pages := []int{0}
	for i := range 200 + int(seed)*10 {
		r := randomRow(rng, i)
		if sut.Fits(r) {
			pages[len(pages)-1]++
		} else {
			assert.True(t, sut.FitsNewPage(r), "row %d should fit on a new page", i)
			pages = append(pages, 1)
		}
		sut.AddRows(r)
	}

	return sut, pages
}

var randomRowWords = strings.Fields("The quarterly maintenance fee approved by the assembly covers roof " +
	"waterproofing, elevator repairs, painting of the north and south facades and the upkeep of every common area")

func randomRow(rng *rand.Rand, i int) core.Row {
	// Half of the rows have a fixed height with short decimals, the other half take the height
	// of a text that wraps over one to three lines.
	if rng.Intn(2) == 0 {
		return row.New(3.3867 * float64(1+rng.Intn(4))).Add(col.New(12))
	}

	words := randomRowWords[:1+rng.Intn(len(randomRowWords))]
	prop := props.Text{Size: 8, Top: 0.8, Bottom: 1, VerticalPadding: 0.7, Left: 1.5, Right: 1.5}
	return row.New().Add(
		text.NewCol(2, "01/10/2026", prop),
		text.NewCol(6, strings.Join(words, " "), prop),
		text.NewCol(2, fmt.Sprintf("ROW%05d", i), prop),
		text.NewCol(2, "$1,000.00", prop),
	)
}

// rowCounts returns the number of rows on each page of the structure.
func rowCounts(structure *node.Node[core.Structure]) []int {
	nexts := structure.GetNexts()
	counts := make([]int, 0, len(nexts))
	for _, p := range nexts {
		counts = append(counts, len(p.GetNexts()))
	}

	return counts
}
