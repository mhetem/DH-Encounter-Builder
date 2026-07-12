package main

import (
	"bytes"
	"fmt"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/jung-kurt/gofpdf"
)

// tagRE matches any HTML tag, e.g. <strong>, </em>, <br/>.
var tagRE = regexp.MustCompile(`<[^>]*>`)

// wsRE collapses runs of whitespace (including newlines) into a single space.
var wsRE = regexp.MustCompile(`\s+`)

// stripHTML removes all HTML tags and unescapes entities so a value renders as
// plain text (used for fields that carry no meaningful markup and for
// measuring wrapped height).
func stripHTML(s string) string {
	s = tagRE.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = wsRE.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// featureHTML normalises a feature description for gofpdf's basic HTML writer:
// <strong>/<em> become the writer's supported <b>/<i>, and any other tags are
// stripped so no raw markup leaks into the PDF. Entities are decoded later, in
// htmlWrite.
func featureHTML(s string) string {
	s = strings.NewReplacer(
		"<strong>", "<b>", "</strong>", "</b>",
		"<STRONG>", "<b>", "</STRONG>", "</b>",
		"<em>", "<i>", "</em>", "</i>",
		"<EM>", "<i>", "</EM>", "</i>",
	).Replace(s)
	s = tagRE.ReplaceAllStringFunc(s, func(tag string) string {
		name := strings.ToLower(strings.Trim(tag, "</> "))
		if i := strings.IndexAny(name, " /"); i >= 0 {
			name = name[:i]
		}
		if allowedTags[name] {
			return tag
		}
		return ""
	})
	return wsRE.ReplaceAllString(s, " ")
}

// allowedTags are the inline tags gofpdf's HTMLBasic writer supports.
var allowedTags = map[string]bool{"b": true, "i": true, "u": true, "br": true}

// Page and card geometry (A4 portrait, millimetres).
const (
	pageW    = 210.0
	pageH    = 297.0
	contentX = 15.0
	contentW = 180.0
	boxX     = 10.0
	boxW     = 190.0
	topY     = 13.0
	bottomY  = pageH - 12.0

	cardPadTop = 3.5
	cardPadBot = 3.5
	cardGap    = 4.0
)

// Layout metrics: font size / line height per block, kept compact so several
// cards fit on a page. measureCard and drawCard must use these identically.
const (
	fsName, lhName       = 15.0, 6.5
	fsTier, lhTier       = 10.0, 4.8
	fsBody, lhBody       = 9.5, 4.4
	fsFeatHdr, lhFeatHdr = 12.0, 5.5

	featIndent = 5.0
	featAfter  = 1.5

	gapStat     = 2.0
	gapRuleTop  = 1.4
	gapRuleBot  = 0.8
	gapFeatHdr  = 2.0
	gapAfterHdr = 0.5
	gapCounters = 2.5

	hpPerRow, stressPerRow = 10, 6
	// Vertical gap between per-copy labelled counter rows (count > 1).
	counterRowGap = 5.0
)

// Palette.
var (
	parchment = [3]int{243, 238, 226}
	ink       = [3]int{26, 22, 18}
	muted     = [3]int{120, 112, 98}
)

// encounterPDF renders adversary cards, packing several per page. Each
// encounter starts on a fresh page and its name is shown as a page header.
func encounterPDF(encounters []EncounterView) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(contentX, topY, contentX)
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	var caption string
	pdf.SetHeaderFunc(func() {
		setFill(pdf, parchment)
		pdf.Rect(0, 0, pageW, pageH, "F")
		if caption != "" {
			setText(pdf, muted)
			pdf.SetFont("Arial", "", 8)
			pdf.SetXY(contentX, 7)
			pdf.CellFormat(contentW, 4, tr(caption), "", 0, "R", false, 0, "")
			setText(pdf, ink)
		}
		pdf.SetXY(contentX, topY)
	})
	// Keep auto page-break as a safety net for a single over-long card.
	pdf.SetAutoPageBreak(true, 12)

	for _, enc := range encounters {
		caption = enc.Name
		pdf.AddPage()
		for _, a := range enc.Adversaries {
			h := measureCard(pdf, a.AdversaryView, a.Count)
			// Start a new page if the card won't fit and we aren't already
			// at the top of a page.
			if pdf.GetY() > topY+0.1 && pdf.GetY()+h > bottomY {
				pdf.AddPage()
			}
			drawCard(pdf, tr, a.AdversaryView, a.Count)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("render pdf: %w", err)
	}
	return buf.Bytes(), nil
}

func cardName(a AdversaryView, count int) string {
	if count > 1 {
		return fmt.Sprintf("%d× %s", count, a.Name)
	}
	return a.Name
}

// drawCard renders one adversary card and draws its rounded border. The border
// is drawn after the content so it can wrap the true height.
func drawCard(pdf *gofpdf.Fpdf, tr func(string) string, a AdversaryView, count int) {
	startY := pdf.GetY()
	startPage := pdf.PageNo()
	pdf.SetY(startY + cardPadTop)
	setText(pdf, ink)

	// Name -----------------------------------------------------------------
	pdf.SetFont("Arial", "B", fsName)
	pdf.MultiCell(contentW, lhName, tr(strings.ToUpper(cardName(a, count))), "", "L", false)

	// Tier + type ----------------------------------------------------------
	pdf.SetFont("Arial", "B", fsTier)
	pdf.MultiCell(contentW, lhTier, tr(fmt.Sprintf("Tier %d %s", a.Tier, a.Type)), "", "L", false)

	// Description ----------------------------------------------------------
	if d := stripHTML(a.Description); d != "" {
		pdf.SetFont("Arial", "I", fsBody)
		pdf.MultiCell(contentW, lhBody, tr(d), "", "L", false)
	}

	// Motives / experiences ------------------------------------------------
	if m := stripHTML(a.Motives); m != "" {
		htmlWrite(pdf, tr, fsBody, lhBody, "<b>Motives &amp; Tactics:</b> "+angleStrip(m))
	}
	if e := stripHTML(a.Experiences); e != "" {
		htmlWrite(pdf, tr, fsBody, lhBody, "<b>Experiences:</b> "+angleStrip(e))
	}

	// Stat box -------------------------------------------------------------
	pdf.Ln(gapStat)
	rule(pdf)
	pdf.Ln(gapRuleTop)
	htmlWrite(pdf, tr, fsBody, lhBody, statRow1(a))
	if a.Attack.Name != "" {
		htmlWrite(pdf, tr, fsBody, lhBody, statRow2(a))
	}
	pdf.Ln(gapRuleBot)
	rule(pdf)

	// Features -------------------------------------------------------------
	if len(a.Features) > 0 {
		pdf.Ln(gapFeatHdr)
		pdf.SetFont("Arial", "B", fsFeatHdr)
		pdf.MultiCell(contentW, lhFeatHdr, "Features", "", "L", false)
		pdf.Ln(gapAfterHdr)
		for _, f := range a.Features {
			head := f.Title
			if f.Type != "" {
				head = fmt.Sprintf("%s - %s", f.Title, f.Type)
			}
			body := fmt.Sprintf("<b><i>%s :</i></b> %s", angleStrip(head), featureHTML(string(f.Description)))
			pdf.SetLeftMargin(contentX + featIndent)
			pdf.SetX(contentX)
			htmlWrite(pdf, tr, fsBody, lhBody, body)
			pdf.SetLeftMargin(contentX)
			pdf.SetX(contentX)
			pdf.Ln(featAfter)
		}
	}

	// Counters -------------------------------------------------------------
	pdf.Ln(gapCounters)
	drawCounters(pdf, tr, a.Hp, a.Stress, count)

	// Border ---------------------------------------------------------------
	endY := pdf.GetY()
	if pdf.PageNo() == startPage {
		setDraw(pdf, ink)
		pdf.SetLineWidth(0.6)
		pdf.RoundedRect(boxX, startY, boxW, endY-startY+cardPadBot, 4, "1234", "D")
	}
	pdf.SetY(endY + cardPadBot + cardGap)
}

// measureCard estimates the rendered height of a card so the packer can decide
// page breaks. It mirrors drawCard block for block.
func measureCard(pdf *gofpdf.Fpdf, a AdversaryView, count int) float64 {
	h := cardPadTop + cardPadBot

	pdf.SetFont("Arial", "B", fsName)
	h += nlines(pdf, strings.ToUpper(cardName(a, count)), contentW) * lhName

	pdf.SetFont("Arial", "B", fsTier)
	h += nlines(pdf, fmt.Sprintf("Tier %d %s", a.Tier, a.Type), contentW) * lhTier

	if d := stripHTML(a.Description); d != "" {
		pdf.SetFont("Arial", "I", fsBody)
		h += nlines(pdf, d, contentW) * lhBody
	}
	pdf.SetFont("Arial", "", fsBody)
	if m := stripHTML(a.Motives); m != "" {
		h += nlines(pdf, "Motives & Tactics: "+m, contentW) * lhBody
	}
	if e := stripHTML(a.Experiences); e != "" {
		h += nlines(pdf, "Experiences: "+e, contentW) * lhBody
	}

	h += gapStat + gapRuleTop
	h += nlines(pdf, stripHTML(statRow1(a)), contentW) * lhBody
	if a.Attack.Name != "" {
		h += nlines(pdf, stripHTML(statRow2(a)), contentW) * lhBody
	}
	h += gapRuleBot

	if len(a.Features) > 0 {
		h += gapFeatHdr
		pdf.SetFont("Arial", "B", fsFeatHdr)
		h += nlines(pdf, "Features", contentW) * lhFeatHdr
		h += gapAfterHdr
		pdf.SetFont("Arial", "", fsBody)
		for _, f := range a.Features {
			head := f.Title
			if f.Type != "" {
				head = fmt.Sprintf("%s - %s", f.Title, f.Type)
			}
			plain := head + " : " + stripHTML(string(f.Description))
			h += nlines(pdf, plain, contentW-featIndent)*lhBody + featAfter
		}
	}

	h += gapCounters + countersHeight(a.Hp, a.Stress, count)
	return h
}

// nlines returns how many lines txt wraps to at width w with the current font.
// gofpdf's SplitText indexes a 256-entry width table by rune, so any character
// above Latin-1 (em dash, smart quotes, ...) would panic; asciiApprox maps such
// runes to a single placeholder so measurement stays safe and close enough.
func nlines(pdf *gofpdf.Fpdf, txt string, w float64) float64 {
	n := len(pdf.SplitText(asciiApprox(txt), w))
	if n == 0 {
		n = 1
	}
	return float64(n)
}

// asciiApprox replaces every non-printable-ASCII rune with a single 'x' so the
// string is safe to pass to SplitText while preserving an approximate length.
func asciiApprox(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= 0x20 && r < 0x7f {
			b.WriteByte(byte(r))
		} else {
			b.WriteByte('x')
		}
	}
	return b.String()
}

func statRow1(a AdversaryView) string {
	return fmt.Sprintf("<b>Difficulty:</b> %s  |  <b>Thresholds:</b> %s  |  <b>HP:</b> %s  |  <b>Stress:</b> %s",
		dash(a.Difficulty), thresholds(a), dash(a.Hp), dash(a.Stress))
}

func statRow2(a AdversaryView) string {
	return strings.TrimRight(fmt.Sprintf("<b>ATK:</b> %s  |  <b>%s:</b> %s  |  %s %s",
		dash(a.Attack.Modifier), a.Attack.Name, dash(a.Attack.Range),
		a.Attack.Damage, a.Attack.DamageType), " ")
}

// drawCounters renders the HP and Stress trackers as rows of empty circles.
// For count > 1 each identical adversary gets its own labelled row so all
// copies can be tracked in the one stat block.
func drawCounters(pdf *gofpdf.Fpdf, tr func(string) string, hp, stress string, count int) {
	y0 := pdf.GetY()
	counterColumn(pdf, tr, "HP", hp, count, contentX, y0, hpPerRow)
	counterColumn(pdf, tr, "Stress", stress, count, contentX+95, y0, stressPerRow)
	pdf.SetXY(contentX, y0+countersHeight(hp, stress, count))
}

// counterColumn draws a tracker column. For a single adversary the label sits
// above a wrapping row of circles; for count > 1 the label is repeated before
// each copy's row of circles.
func counterColumn(pdf *gofpdf.Fpdf, tr func(string) string, label, raw string, count int, x, y float64, defPerRow int) {
	setText(pdf, ink)
	pdf.SetFont("Arial", "", fsBody)
	labelW := pdf.GetStringWidth(label) + 2.5

	n := atoiSafe(raw)
	if n <= 0 {
		txt := label
		if v := strings.TrimSpace(raw); v != "" {
			txt = label + " " + v
		}
		pdf.SetXY(x, y)
		pdf.CellFormat(80, 5, tr(txt), "", 0, "L", false, 0, "")
		return
	}

	setDraw(pdf, ink)
	pdf.SetLineWidth(0.3)
	const r, gapX = 1.6, 4.4

	if count <= 1 {
		pdf.SetXY(x, y)
		pdf.CellFormat(labelW, 5, tr(label), "", 0, "L", false, 0, "")
		for i := range n {
			cx := x + float64(i%defPerRow)*gapX + r
			cy := y + 6.5 + float64(i/defPerRow)*4.6
			pdf.Circle(cx, cy, r, "D")
		}
		return
	}

	for g := range count {
		gy := y + float64(g)*counterRowGap
		pdf.SetXY(x, gy)
		pdf.CellFormat(labelW, 4.5, tr(label), "", 0, "L", false, 0, "")
		for j := range n {
			cx := x + labelW + float64(j)*gapX + r
			cy := gy + 2.2
			pdf.Circle(cx, cy, r, "D")
		}
	}
}

// countersHeight is the vertical space the HP/Stress trackers occupy.
func countersHeight(hp, stress string, count int) float64 {
	if count > 1 {
		return float64(count)*counterRowGap + 2.0
	}
	rows := counterRows(hp, hpPerRow)
	if r := counterRows(stress, stressPerRow); r > rows {
		rows = r
	}
	if rows < 1 {
		rows = 1
	}
	return 6.5 + float64(rows)*4.6
}

func counterRows(raw string, perRow int) int {
	n := atoiSafe(raw)
	if n <= 0 {
		return 1
	}
	return (n + perRow - 1) / perRow
}

// htmlWrite renders an inline-HTML string (b/i/u/br) at font size, wrapping at
// the right margin, then advances one line.
func htmlWrite(pdf *gofpdf.Fpdf, tr func(string) string, size, lineHt float64, s string) {
	pdf.SetFont("Arial", "", size)
	setText(pdf, ink)
	writer := pdf.HTMLBasicNew()
	// The writer treats < > as tag delimiters but does not decode HTML
	// entities, so decode them here (this leaves our <b>/<i> tags intact).
	writer.Write(lineHt, tr(html.UnescapeString(s)))
	pdf.Ln(lineHt)
}

// rule draws a full-width horizontal line at the current Y.
func rule(pdf *gofpdf.Fpdf) {
	setDraw(pdf, ink)
	pdf.SetLineWidth(0.3)
	y := pdf.GetY()
	pdf.Line(contentX, y, contentX+contentW, y)
}

func thresholds(a AdversaryView) string {
	minor, major := strings.TrimSpace(a.ThresholdMinor), strings.TrimSpace(a.ThresholdMajor)
	if minor == "" && major == "" {
		return "—"
	}
	return fmt.Sprintf("%s / %s", dash(minor), dash(major))
}

// angleStrip removes stray angle brackets from plain values so they aren't
// mistaken for tags by the HTML writer (entities are decoded in htmlWrite).
func angleStrip(s string) string {
	return strings.NewReplacer("<", "", ">", "").Replace(s)
}

// dash returns an em dash for empty values.
func dash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

// atoiSafe parses a leading integer, returning 0 when the value isn't numeric.
func atoiSafe(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return int(math.Max(0, float64(n)))
}

func setFill(pdf *gofpdf.Fpdf, c [3]int) { pdf.SetFillColor(c[0], c[1], c[2]) }
func setDraw(pdf *gofpdf.Fpdf, c [3]int) { pdf.SetDrawColor(c[0], c[1], c[2]) }
func setText(pdf *gofpdf.Fpdf, c [3]int) { pdf.SetTextColor(c[0], c[1], c[2]) }
