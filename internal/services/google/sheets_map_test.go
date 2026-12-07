package google

import (
	"strings"
	"testing"
	"time"

	"github.com/earthboundkid/assert"
	"github.com/spotlightpa/almanack/internal/utils/stringx"
)

func TestTooltipCards(t *testing.T) {
	cases := []struct {
		tooltipType     string
		desktop, mobile bool
	}{
		{"", false, false},
		{"Bubbles", false, false},
		{"Cards", true, true},
		{"cards", true, true},
		{"Cards (desktop only)", true, false},
		{"Cards (mobile only)", false, true},
	}
	for _, tc := range cases {
		assert.Continues(t).
			Equal(tooltipCards(tc.tooltipType, "desktop"), tc.desktop).
			Equal(tooltipCards(tc.tooltipType, "mobile"), tc.mobile)
	}
}

func TestSheetPercent(t *testing.T) {
	cases := map[string]string{
		"":     "",
		"20%":  "0.2",
		"0.2":  "0.2",
		"20":   "0.2",
		"100%": "1",
		"abc":  "",
	}
	for in, want := range cases {
		assert.Continues(t).Equal(sheetPercent(in), want)
	}
}

func TestTemplateAttr(t *testing.T) {
	assert.Continues(t).
		Equal(templateAttr("\na\nb\n"), "a<br>b").
		Equal(templateAttr(`a\nb`), "a<br>b").
		Equal(templateAttr(`<div class="x">`), "<div class='x'>")
}

func toMarkdown(m MapSheet, featuredMD string) (string, error) {
	fm, err := stringx.ToToml(m.Frontmatter())
	if err != nil {
		return "", err
	}
	return "+++\n" + fm + "+++\n\n" + m.Body(featuredMD), nil
}

func TestNormalizeSheetID(t *testing.T) {
	id := strings.Repeat("aB3-_", 8) + "xyz0"
	be := assert.Continues(t)
	be.Equal(be.OK(NormalizeSheetID(id)), id)
	be.Equal(be.OK(NormalizeSheetID("https://docs.google.com/spreadsheets/d/"+id+"/edit#gid=0")), id)
	be.NotOK(NormalizeSheetID(""))
	be.NotOK(NormalizeSheetID("https://docs.google.com/document/d/" + id + "/edit"))
	be.NotOK(NormalizeSheetID(id[1:] + "!"))
}

func TestSheetSection(t *testing.T) {
	assert.Continues(t).
		Equal(sheetSection(""), "news").
		Equal(sheetSection(" Berks "), "berks")
}

func TestMapPageDefaultShareImage(t *testing.T) {
	be := assert.FailsNow(t)
	page := MapPage{Slug: "reading-map", Headline: "Find Your District"}
	md := be.OK(toMarkdown(&page, ""))
	be.True(strings.Contains(md, `image = "2020/06/01fdjfj1nf20rwxt.jpeg"`)).
		True(strings.Contains(md, `image-description = "Spotlight PA"`))
}

func TestMapPageToMarkdown(t *testing.T) {
	be := assert.FailsNow(t)
	page := MapPage{
		Slug:             "reading-map",
		Headline:         "Find Your District",
		Byline:           "Hanna Holthaus",
		PublishedAt:      time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC),
		TooltipsEnabled:  true,
		TooltipValue:     "<b>{{Member}}</b>\n{{column}}\n<i>{{Party}}</i>",
		DesktopCards:     true,
		GeoJSON:          "https://example.com/map.geojson",
		ShareImage:       "2026/07/share.png",
		ShareImageDesc:   "Map of Reading council districts",
		ShareImageCredit: "Reporter / Spotlight PA",
	}
	md := be.OK(toMarkdown(&page, ""))
	be.True(strings.Contains(md, `tooltips="true"`)).
		True(strings.Contains(md, `desktop-display="card"`)).
		False(strings.Contains(md, "mobile-display")).
		False(strings.Contains(md, "eyebrow=")).
		True(strings.Contains(md, "{{column}}")).
		True(strings.Contains(md, `geojson="https://example.com/map.geojson"`)).
		True(strings.Contains(md, `image = "2026/07/share.png"`)).
		True(strings.Contains(md, `image-description = "Map of Reading council districts"`)).
		True(strings.Contains(md, `image-gravity = "ce"`)).
		True(strings.Contains(md, `image-credit = "Reporter / Spotlight PA"`))
	be.Equal(page.ShareImagePath(), "2026/07/share.png")
	be.Equal((&MapPage{}).ShareImagePath(), defaultShareImage)
}

func TestSheetPublished(t *testing.T) {
	be := assert.FailsNow(t)
	got := be.OK(sheetPublished("2026-07-20"))
	be.Equal(got.Format("2006-01-02 MST"), "2026-07-20 EDT")
	be.NotOK(sheetPublished(""))
	be.NotOK(sheetPublished("July 20"))
}

func TestSheetTopics(t *testing.T) {
	be := assert.Continues(t)
	be.SlicesEqual(sheetTopics("Local Government, Berks County ,,"), []string{"Local Government", "Berks County"})
	be.Equal(len(sheetTopics("")), 0)
}

func TestMapPageCredits(t *testing.T) {
	be := assert.FailsNow(t)
	page := MapPage{
		Slug: "reading-map",
		Credits: []MapCredit{
			{Eyebrow: "Reporting", Name: "Hanna Holthaus", Email: "hanna@spotlightpa.org"},
			{Name: "Alexandra Harris", Role: "Developer"},
		},
	}
	md := be.OK(toMarkdown(&page, "Story text"))
	be.True(strings.Contains(md, "Story text\n{{<featured/footer>}}")).
		True(strings.Contains(md, `{{<featured/credit eyebrow="Reporting" name="Hanna Holthaus" email="hanna@spotlightpa.org">}}`)).
		True(strings.Contains(md, `{{<featured/credit name="Alexandra Harris" role="Developer">}}`)).
		True(strings.HasSuffix(md, "{{</featured/footer>}}\n"))
	be.False(strings.Contains(be.OK(toMarkdown(&MapPage{Slug: "x"}, "")), "featured/footer"))
	be.True(strings.HasSuffix(be.OK(toMarkdown(&MapPage{Slug: "x"}, "Story text")), "Story text\n{{<featured/footer>}}\n{{</featured/footer>}}\n"))
}

func TestMapPageHeadlineOverrides(t *testing.T) {
	be := assert.FailsNow(t)
	page := MapPage{
		Slug:        "reading-map",
		Headline:    "Find Your District",
		LinkTitle:   "Find Your Reading City Council District",
		SEOHeadline: "Reading City Council District Map",
	}
	md := be.OK(toMarkdown(&page, ""))
	be.True(strings.Contains(md, `title = "Find Your District"`)).
		True(strings.Contains(md, `linktitle = "Find Your Reading City Council District"`)).
		True(strings.Contains(md, `title-tag = "Reading City Council District Map"`))

	page = MapPage{Slug: "reading-map", Headline: "Find Your District"}
	md = be.OK(toMarkdown(&page, ""))
	be.True(strings.Contains(md, `title-tag = "Find Your District"`)).
		False(strings.Contains(md, "linktitle"))
}
