package maroto_test

import (
	"log"

	"github.com/johnfercher/maroto/v2/pkg/components/text"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/code"
	"github.com/johnfercher/maroto/v2/pkg/components/page"
	"github.com/johnfercher/maroto/v2/pkg/config"
)

// ExampleNew demonstrates how to create a maroto instance.
func ExampleNew() {
	// optional
	b := config.NewBuilder()
	cfg := b.Build()

	m := maroto.New(cfg) // cfg is an optional

	// Do things and generate
	_, _ = m.Generate()
}

// ExampleNewMetricsDecorator demonstrates how to create a maroto metrics decorator instance.
func ExampleNewMetricsDecorator() {
	// optional
	b := config.NewBuilder()
	cfg := b.Build()

	mrt := maroto.New(cfg)               // cfg is an optional
	m := maroto.NewMetricsDecorator(mrt) // decorator of maroto

	// Do things and generate
	_, _ = m.Generate()
}

// ExampleMaroto_AddPages demonstrates how to add a new page in maroto.
func ExampleMaroto_AddPages() {
	m := maroto.New()

	p := page.New()
	p.Add(code.NewBarRow(10, "barcode"))

	m.AddPages(p)

	// Do things and generate
}

// ExampleMaroto_AddRows demonstrates how to add new rows in maroto.
func ExampleMaroto_AddRows() {
	m := maroto.New()

	m.AddRows(
		code.NewBarRow(12, "barcode"),
		text.NewRow(12, "text"),
	)

	// Do things and generate
}

// ExampleMaroto_AddRow demonstrates how to add a new row in maroto.
func ExampleMaroto_AddRow() {
	m := maroto.New()

	m.AddRow(10, text.NewCol(12, "text"))

	// Do things and generate
}

// ExampleMaroto_FitlnCurrentPage demonstrate how to check if the new line fits on the current page
func ExampleMaroto_FitlnCurrentPage() {
	m := maroto.New()

	m.FitlnCurrentPage(12)

	// Do things and generate
}

// ExampleMaroto_MeasureRows demonstrates how to get the height rows would take, without adding them.
func ExampleMaroto_MeasureRows() {
	m := maroto.New()

	height := m.MeasureRows(text.NewAutoRow("a text long enough to wrap takes the height of its lines"))
	_ = height

	// Do things and generate
}

// ExampleMaroto_Fits demonstrates how to keep a title on the same page as the row that follows it.
func ExampleMaroto_Fits() {
	m := maroto.New()

	title := text.NewRow(10, "title")
	first := text.NewAutoRow("the first row of the content, of any height")

	if !m.Fits(title, first) && m.FitsNewPage(title, first) {
		m.AddPages(page.New())
	}
	m.AddRows(title, first)

	// Do things and generate
}

// ExampleMaroto_FitsNewPage demonstrates how to check if rows fit on one page at all.
func ExampleMaroto_FitsNewPage() {
	m := maroto.New()

	m.FitsNewPage(text.NewRow(10, "title"), text.NewRow(20, "content"))

	// Do things and generate
}

// ExampleMaroto_FitlnCurrentPage demonstrate how to check if the new line fits on the current page
func ExampleMaroto_GetCurrentConfig() {
	m := maroto.New()

	m.GetCurrentConfig()

	// Do things and generate
}

// ExampleMaroto_RegisterHeader demonstrates how to register a header to me added in every new page.
// An error is returned if the area occupied by the header is greater than the page area.
func ExampleMaroto_RegisterHeader() {
	m := maroto.New()

	err := m.RegisterHeader(
		code.NewBarRow(12, "barcode"),
		text.NewRow(12, "text"))
	if err != nil {
		panic(err)
	}

	// Do things and generate
}

// ExampleMaroto_RegisterFooter demonstrates how to register a footer to me added in every new page.
// An error is returned if the area occupied by the footer is greater than the page area.
func ExampleMaroto_RegisterFooter() {
	m := maroto.New()

	err := m.RegisterFooter(
		code.NewBarRow(12, "barcode"),
		text.NewRow(12, "text"))
	if err != nil {
		panic(err)
	}

	// Do things and generate
}

// ExampleMaroto_Generate demonstrates how to generate a file.
func ExampleMaroto_Generate() {
	m := maroto.New()

	// Add rows, pages and etc.

	doc, err := m.Generate()
	if err != nil {
		log.Fatal(err)
	}

	// You can retrieve as Base64, Save file, Merge with another file or GetReport.
	_ = doc.GetBytes()
}

// ExampleMarotoGetStruct demonstrates how to get maroto component tree
func ExampleMaroto_GetStructure() {
	m := maroto.New()

	m.AddRow(40, text.NewCol(12, "text"))

	m.GetStructure()

	// Do things and generate
}
