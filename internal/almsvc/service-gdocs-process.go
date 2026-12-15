package almsvc

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/carlmjohnson/requests"
	"github.com/earthboundkid/bytemap/v2"
	"github.com/earthboundkid/errorx/v2"
	"github.com/earthboundkid/xhtml"
	"github.com/spotlightpa/almanack/internal/almlog"
	"github.com/spotlightpa/almanack/internal/convert/blocko"
	"github.com/spotlightpa/almanack/internal/convert/tableaux"
	"github.com/spotlightpa/almanack/internal/db"
	"github.com/spotlightpa/almanack/internal/services/gdocs"
	"github.com/spotlightpa/almanack/internal/utils/must"
	"github.com/spotlightpa/almanack/internal/utils/pgxutil"
	"github.com/spotlightpa/almanack/internal/utils/shortcode"
	"github.com/spotlightpa/almanack/internal/utils/stringx"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func (svc Services) ProcessGDocsDoc(ctx context.Context, dbDoc db.GDocsDoc) (err error) {
	defer errorx.Trace(&err)

	docHTML := gdocs.Convert(&dbDoc.Document)
	if n := xhtml.Select(docHTML, xhtml.WithAtom(atom.Data)); n != nil {
		return fmt.Errorf(
			"document unexpectedly contains <data> element: %q",
			xhtml.OuterHTML(n),
		)
	}

	// First remove everything after a ###
	removeTail(docHTML)

	warnings, err := svc.processDocExternals(ctx, &dbDoc, docHTML)
	if err != nil {
		return err
	}

	metadata, embeds, _, richText, rawHTML, md, warnings2 := processDocHTML(docHTML)
	warnings = append(warnings, warnings2...)

	// Default slug is article title
	metadata.InternalID = cmp.Or(metadata.InternalID, dbDoc.Document.Title)

	// database slices must not be "null"
	embeds = pgxutil.NilSliceToEmpty(embeds)
	warnings = pgxutil.NilSliceToEmpty(warnings)

	// Save to database
	_, err = svc.Queries.UpdateGDocsDoc(ctx, db.UpdateGDocsDocParams{
		ID:              dbDoc.ID,
		Metadata:        metadata,
		Embeds:          embeds,
		RichText:        xhtml.InnerHTMLBlocks(richText),
		RawHtml:         xhtml.InnerHTMLBlocks(rawHTML),
		ArticleMarkdown: md,
		Warnings:        warnings,
		WordCount:       int32(stringx.WordCount(xhtml.TextContent(richText))),
	})
	return err
}

func removeTail(n *html.Node) {
	for c := range n.ChildNodes() {
		if c.DataAtom == atom.Table {
			continue
		}
		if !blocko.BlockElements.Contains(c.DataAtom) {
			continue
		}
		if text := xhtml.TextContent(c); text != "###" {
			continue
		}

		remove := []*html.Node{c}
		for sibling := c.NextSibling; sibling != nil; sibling = sibling.NextSibling {
			remove = append(remove, sibling)
		}
		xhtml.RemoveAll(remove)
		return
	}
}

func (svc Services) processDocExternals(ctx context.Context, dbDoc *db.GDocsDoc, docHTML *html.Node) (warnings []string, err error) {
	// Get existing image uploads
	rows, err := svc.Queries.ListGDocsImagesByExternalID(ctx, dbDoc.ExternalID)
	if err != nil {
		return nil, err
	}

	objID2Path := make(map[string]string, len(rows))
	for _, row := range rows {
		objID2Path[row.DocObjectID] = row.Path
	}

	// Handle image uploads/database lookups
	for tbl := range tableaux.Tables(docHTML) {
		switch label := tbl.Label(); label {
		case "photo", "image", "photograph", "illustration", "illo",
			"spl-photo", "partner-photo", "spl-image", "partner-image",
			"picture-wide", "photo-wide", "picture-left", "photo-left",
			"picture-right", "photo-right":
			if warning := svc.replaceImagePath(
				ctx, tbl, dbDoc.ExternalID, objID2Path,
			); warning != "" {
				warnings = append(warnings, warning)
			}

		case "metadata", "info":
			if warning := svc.replaceMetadataImagePath(
				ctx, tbl, dbDoc.ExternalID, objID2Path,
			); warning != "" {
				warnings = append(warnings, warning)
			}

		case "card":
			if warning := svc.replaceCardImagePath(
				ctx, tbl, dbDoc.ExternalID, objID2Path,
			); warning != "" {
				warnings = append(warnings, warning)
			}
		}
	}
	return warnings, nil
}

func (svc Services) replaceImagePath(
	ctx context.Context,
	tbl *tableaux.Table,
	externalID string,
	objID2Path map[string]string,
) (warning string) {
	if path := xhtml.TextContent(tbl.Value("path")); path != "" {
		return ""
	}
	imageEmbed := &db.EmbedImage{
		Credit:  xhtml.TextContent(tbl.Value("credit")),
		Caption: xhtml.TextContent(tbl.Value("caption")),
		Description: cmp.Or(
			xhtml.TextContent(tbl.Value("description")),
			xhtml.TextContent(tbl.Value("alt")),
		),
	}
	return svc.findAndReplaceImagePath(ctx, tbl, tbl.Node, externalID, objID2Path, imageEmbed)
}

func (svc Services) replaceMetadataImagePath(
	ctx context.Context,
	tbl *tableaux.Table,
	externalID string,
	objID2Path map[string]string,
) (warning string) {
	if path := cmp.Or(
		xhtml.TextContent(tbl.Value("lede image path")),
		xhtml.TextContent(tbl.Value("lead image path")),
		xhtml.TextContent(tbl.Value("path")),
	); path != "" {
		return ""
	}
	cell := tbl.ValueOrNext("lede image")
	if cell == nil {
		cell = tbl.ValueOrNext("lead image")
	}
	if cell == nil {
		return ""
	}
	imageEmbed := &db.EmbedImage{
		Credit: cmp.Or(
			xhtml.TextContent(tbl.Value("lede image credit")),
			xhtml.TextContent(tbl.Value("lead image credit")),
			xhtml.TextContent(tbl.Value("credit")),
		),
		Description: cmp.Or(
			xhtml.TextContent(tbl.Value("lede image description")),
			xhtml.TextContent(tbl.Value("lead image description")),
			xhtml.TextContent(tbl.Value("lede image alt")),
			xhtml.TextContent(tbl.Value("lead image alt")),
			xhtml.TextContent(tbl.Value("alt")),
		),
	}
	return svc.findAndReplaceImagePath(ctx, tbl, cell, externalID, objID2Path, imageEmbed)
}

func (svc Services) replaceCardImagePath(
	ctx context.Context,
	tbl *tableaux.Table,
	externalID string,
	objID2Path map[string]string,
) (warning string) {
	if path := cmp.Or(
		xhtml.TextContent(tbl.Value("image path")),
		xhtml.TextContent(tbl.Value("path")),
	); path != "" {
		return ""
	}
	cell := tbl.ValueOrNext("image")
	if cell == nil {
		return ""
	}
	imageEmbed := &db.EmbedImage{
		Credit: cmp.Or(
			xhtml.TextContent(tbl.Value("image credit")),
			xhtml.TextContent(tbl.Value("credit")),
		),
		Description: cmp.Or(
			xhtml.TextContent(tbl.Value("image description")),
			xhtml.TextContent(tbl.Value("image alt")),
			xhtml.TextContent(tbl.Value("alt")),
		),
	}
	return svc.findAndReplaceImagePath(ctx, tbl, cell, externalID, objID2Path, imageEmbed)
}

func (svc Services) findAndReplaceImagePath(
	ctx context.Context,
	tbl *tableaux.Table,
	cell *html.Node,
	externalID string,
	objID2Path map[string]string,
	imageEmbed *db.EmbedImage,
) (warning string) {
	// Look for a link to Google Drive or a link around an image
	href := ""
	if linkTag := xhtml.Select(cell, xhtml.WithAtom(atom.A)); linkTag != nil {
		href = xhtml.Attr(linkTag, "href")
	}

	if href != "" {
		path, err := svc.ReplaceAndUploadImageURL(ctx, href, imageEmbed.Description, imageEmbed.Credit)
		switch {
		case err == nil:
			tbl.Set("path", path)
			return ""
		case errors.Is(err, requests.ErrValidator):
			// Try GDocs object-ID upload next
		case err != nil:
			l := almlog.FromContext(ctx)
			l.ErrorContext(ctx, "findAndReplaceImagePath: ReplaceAndUploadImageURL", "err", err)
			return fmt.Sprintf("An error occurred when processing images: %v.", err)
		}
	}

	image := xhtml.Select(cell, xhtml.WithAtom(atom.Img))
	if image == nil {
		return ""
	}
	objID := xhtml.Attr(image, "data-oid")
	if path := objID2Path[objID]; path != "" {
		tbl.Set("path", path)
		return ""
	}
	src := xhtml.Attr(image, "src")
	if uploadErr := svc.UploadGDocsImage(ctx, UploadGDocsImageParams{
		ExternalID:  externalID,
		DocObjectID: objID,
		ImageURL:    src,
		Embed:       imageEmbed,
	}); uploadErr != nil {
		l := almlog.FromContext(ctx)
		l.ErrorContext(ctx, "findAndReplaceImagePath: UploadGDocsImage", "err", uploadErr)
		return fmt.Sprintf("An error occurred when processing images: %v.", uploadErr)
	}
	tbl.Set("path", imageEmbed.Path)
	return ""
}

// dataTagType is a string enum of possible types in
// <data type="" value=""> elements used to pass information
// from intermediate HTML to final processed documents
type dataTagType string

const (
	dtSpotlightRaw  dataTagType = "spl"
	dtSpotlightText dataTagType = "spl-text"
	dtPartnerText   dataTagType = "partner-text"
	dtDBEmbed       dataTagType = "db-embed"
)

func newDataTag(dtype dataTagType, value string) *html.Node {
	data := xhtml.New("data", "type", string(dtype), "value", value)
	return data
}

func dbEmbedFromString(s string) db.Embed {
	var dbembed db.Embed
	must.Do(json.Unmarshal([]byte(s), &dbembed))
	return dbembed
}

func dbEmbedToString(embed *db.Embed) string {
	return string(must.Get(json.Marshal(*embed)))
}

// dataEls yields a tuple of elements and their value attribute
// for data elements with a matching type="" attribute.
func dataEls(n *html.Node, tag dataTagType) iter.Seq2[*html.Node, string] {
	return func(yield func(*html.Node, string) bool) {
		els := xhtml.SelectSlice(n, xhtml.WithAtom(atom.Data).And(xhtml.WithAttr("type", string(tag))))
		for _, el := range els {
			if !yield(el, xhtml.Attr(el, "value")) {
				return
			}
		}
	}
}

var ascii = bytemap.Range(0, 127)

func processDocHTML(docHTML *html.Node) (
	metadata db.GDocsMetadata,
	embeds []db.Embed,
	intDoc, richText, rawHTML *html.Node,
	markdown string,
	warnings []string,
) {
	metadata, embeds, warnings, intDoc = createIntermediateDoc(docHTML)
	richText = intermediateDocToPartnerRichText(intDoc)
	rawHTML = intermediateDocToPartnerHTML(intDoc)
	markdown = intermediateDocToMarkdown(intDoc)
	return
}

func createIntermediateDoc(docHTML *html.Node) (
	metadata db.GDocsMetadata,
	embeds db.Embeds,
	warnings []string,
	intermediateDoc *html.Node,
) {
	// Now collect the embeds array and metadata
	tableN := 0
	var openGroup string
	var groupTail *html.Node
	closeGroup := func() {
		closer := newDataTag(dtSpotlightText, "{{</"+groupShortcodes[openGroup]+">}}")
		groupTail.Parent.InsertBefore(closer, groupTail.NextSibling)
		openGroup = ""
	}
	for tbl := range tableaux.Tables(docHTML) {
		tableN++
		switch label := tbl.Label(); label {
		case "html", "embed", "raw", "script":
			embedHTML := xhtml.TextContent(tbl.At(1, 0))
			embeds.Append(db.RawEmbedTag, embedHTML)
			if !ascii.Contains(embedHTML) {
				warnings = append(warnings, fmt.Sprintf(
					"Embed #%d contains unusual characters.", embeds.Last().N,
				))
			}
			if !xhtml.IsBalanced(embedHTML) {
				warnings = append(warnings, fmt.Sprintf(
					"Embed #%d seems to contain unbalanced HTML.", embeds.Last().N,
				))
			}
			data := newDataTag(dtDBEmbed, dbEmbedToString(embeds.Last()))
			tbl.ReplaceWith(data)

		case "spl", "spl-embed":
			embedHTML := xhtml.TextContent(tbl.At(1, 0))
			if !strings.Contains(embedHTML, "{{<") && !xhtml.IsBalanced(embedHTML) {
				warnings = append(warnings,
					"Spotlight PA embed seems to contain unbalanced HTML.")
			}
			data := newDataTag(dtSpotlightRaw, embedHTML)
			tbl.ReplaceWith(data)

		case "spl-text":
			s := markdownify(tbl.At(1, 0))
			data := newDataTag(dtSpotlightText, s)
			tbl.ReplaceWith(data)

		case "partner-embed":
			embedHTML := xhtml.TextContent(tbl.At(1, 0))
			embeds.Append(db.PartnerRawEmbedTag, embedHTML)
			if !ascii.Contains(embedHTML) {
				warnings = append(warnings, fmt.Sprintf(
					"Embed #%d contains unusual characters.", embeds.Last().N,
				))
			}
			if !xhtml.IsBalanced(embedHTML) {
				warnings = append(warnings, fmt.Sprintf(
					"Embed #%d seems to contain unbalanced HTML.", embeds.Last().N,
				))
			}
			data := newDataTag(dtDBEmbed, dbEmbedToString(embeds.Last()))
			tbl.ReplaceWith(data)

		case "partner-text":
			n := xhtml.Clone(tbl.At(1, 0))
			blocko.MergeSiblings(n)
			blocko.RemoveEmptyP(n)
			blocko.RemoveMarks(n)
			data := newDataTag(dtPartnerText, xhtml.InnerHTMLBlocks(n))
			tbl.ReplaceWith(data)

		case "photo", "image", "photograph", "illustration", "illo",
			"spl-photo", "partner-photo", "spl-image", "partner-image",
			"picture-wide", "photo-wide", "picture-left", "photo-left",
			"picture-right", "photo-right":
			var kind string
			switch label {
			case "spl-photo", "spl-image":
				kind = "spl"
			case "partner-photo", "partner-image":
				kind = "partner"
			case "picture-wide", "photo-wide":
				kind = "wide"
			case "picture-left", "photo-left":
				kind = "left"
			case "picture-right", "photo-right":
				kind = "right"
			default:
				kind = "all"
			}
			if openGroup != "" && !followsNode(groupTail, tbl.Node) {
				warnings = append(warnings, fmt.Sprintf(
					"Table #%d: %s has no end table, so it was closed before this photo", tableN, openGroup))
				closeGroup()
			}
			if openGroup != "" && kind == "all" {
				kind = openGroup
			}
			imageEmbed := processImage(tbl.Cells, kind)
			if imageEmbed.Path == "" {
				tbl.RemoveFromParent()
				warnings = append(warnings, fmt.Sprintf("Table #%d: missing image", tableN))
			} else {
				embeds.AppendImage(*imageEmbed)
				if kind != "spl" && stringx.IsWhitespace(imageEmbed.Description) {
					warnings = append(warnings, fmt.Sprintf("Image embed #%d missing alt description.", embeds.Last().N))
				}
				data := newDataTag(dtDBEmbed, dbEmbedToString(embeds.Last()))
				tbl.ReplaceWith(data)
				if kind == "spl" {
					embeds.DropLast()
				}
				if kind == openGroup {
					groupTail = data
				}
			}

		case "gallery", "side by side", "side-by-side":
			if openGroup != "" {
				warnings = append(warnings, fmt.Sprintf(
					"Table #%d: %s starts before the previous %s ends", tableN, label, openGroup))
				closeGroup()
			}
			openGroup = strings.ReplaceAll(label, " ", "-")
			groupTail = newDataTag(dtSpotlightText, "{{<"+groupShortcodes[openGroup]+">}}")
			tbl.ReplaceWith(groupTail)

		case "end gallery", "end side by side", "end side-by-side":
			group := strings.ReplaceAll(strings.TrimPrefix(label, "end "), " ", "-")
			if group != openGroup {
				warnings = append(warnings, fmt.Sprintf(
					"Table #%d: %s has no matching start table", tableN, label))
				tbl.RemoveFromParent()
				break
			}
			tbl.RemoveFromParent()
			closeGroup()

		case "vertical video", "vertical video left", "vertical video right",
			"vertical-video", "vertical-video-left", "vertical-video-right":
			attrs := map[string]string{
				"url":         strings.TrimSpace(xhtml.TextContent(tbl.Value("url"))),
				"description": xhtml.TextContent(tbl.Value("description")),
				"caption":     xhtml.TextContent(tbl.Value("caption")),
				"credit":      xhtml.TextContent(tbl.Value("credit")),
			}
			attrs["align"] = labelSide(label)
			maps.DeleteFunc(attrs, func(k, v string) bool {
				return v == ""
			})
			if attrs["url"] == "" {
				tbl.RemoveFromParent()
				warnings = append(warnings, fmt.Sprintf("Table #%d: missing video URL", tableN))
				break
			}
			container := xhtml.New("div")
			container.AppendChild(newDataTag(dtSpotlightText,
				shortcode.New("vertical-video", stringx.FlattenMap(attrs)...)))
			div := xhtml.New("div")
			p := xhtml.New("p")
			a := xhtml.New("a", "href", attrs["url"])
			xhtml.AppendText(a, "Watch the video")
			p.AppendChild(a)
			div.AppendChild(p)
			container.AppendChild(newDataTag(dtPartnerText, xhtml.InnerHTMLBlocks(div)))
			tbl.ReplaceWith(container)
			xhtml.UnnestChildren(container)

		case "pull quote", "pull quote left", "pull quote right",
			"pull-quote", "pull-quote-left", "pull-quote-right",
			"pullquote", "pullquote left", "pullquote right",
			"pullquote-left", "pullquote-right":
			quote := strings.TrimSpace(xhtml.TextContent(tbl.Value("quote")))
			if quote == "" {
				tbl.RemoveFromParent()
				warnings = append(warnings, fmt.Sprintf("Table #%d: missing pull quote", tableN))
				break
			}
			attrs := map[string]string{
				"cite": xhtml.TextContent(tbl.Value("attribution")),
				"side": labelSide(label),
			}
			maps.DeleteFunc(attrs, func(k, v string) bool {
				return v == ""
			})
			s := shortcode.New("featured/pullquote", stringx.FlattenMap(attrs)...) +
				html.EscapeString(quote) +
				"{{</featured/pullquote>}}"
			tbl.ReplaceWith(newDataTag(dtSpotlightText, s))

		case "sidebar", "sidebar left", "sidebar right":
			body := strings.TrimSpace(markdownify(tbl.ValueOrNext("body")))
			if body == "" {
				tbl.RemoveFromParent()
				warnings = append(warnings, fmt.Sprintf("Table #%d: missing sidebar body", tableN))
				break
			}
			hed := cmp.Or(
				xhtml.TextContent(tbl.Value("hed")),
				xhtml.TextContent(tbl.Value("heading")),
			)
			attrs := map[string]string{
				"hed":  hed,
				"side": labelSide(label),
			}
			maps.DeleteFunc(attrs, func(k, v string) bool {
				return v == ""
			})
			container := xhtml.New("div")
			container.AppendChild(newDataTag(dtSpotlightText,
				shortcode.New("sidebar-box", stringx.FlattenMap(attrs)...)+
					"\n"+body+"\n{{</sidebar-box>}}"))
			query := []string{"hed", hed}
			for el := tbl.ValueOrNext("body").FirstChild; el != nil; el = el.NextSibling {
				switch el.DataAtom {
				case atom.Ul, atom.Ol:
					for li := range xhtml.SelectAll(el, xhtml.WithAtom(atom.Li)) {
						query = append(query, "li", strings.TrimSpace(xhtml.TextContent(li)))
					}
				default:
					if text := strings.TrimSpace(xhtml.TextContent(el)); text != "" {
						query = append(query, "p", text)
					}
				}
			}
			embeds.Append(db.PartnerRawEmbedTag, sidebarEmbedCode(query))
			container.AppendChild(newDataTag(dtDBEmbed, dbEmbedToString(embeds.Last())))
			tbl.ReplaceWith(container)
			xhtml.UnnestChildren(container)

		case "timeline", "chronology":
			var hed string
			var buf strings.Builder
			var query []string
			for _, row := range tbl.Cells[1:] {
				if len(row) < 2 {
					continue
				}
				key := strings.TrimSpace(xhtml.TextContent(row[0]))
				switch strings.ToLower(key) {
				case "hed", "heading":
					hed = strings.TrimSpace(xhtml.TextContent(row[1]))
					continue
				case "date":
					continue
				}
				event := strings.TrimSpace(markdownify(row[1]))
				if key == "" || event == "" {
					continue
				}
				buf.WriteString(shortcode.New("timeline-item", "date", key))
				buf.WriteString("\n" + event + "\n{{</timeline-item>}}\n")
				query = append(query,
					"date", key,
					"event", strings.TrimSpace(xhtml.TextContent(row[1])))
			}
			if buf.Len() == 0 {
				tbl.RemoveFromParent()
				warnings = append(warnings, fmt.Sprintf("Table #%d: timeline has no entries", tableN))
				break
			}
			var attrs []string
			if hed != "" {
				attrs = []string{"hed", hed}
			}
			container := xhtml.New("div")
			container.AppendChild(newDataTag(dtSpotlightText,
				shortcode.New("timeline", attrs...)+"\n"+buf.String()+"{{</timeline>}}"))
			query = append([]string{"type", "timeline", "hed", hed}, query...)
			embeds.Append(db.PartnerRawEmbedTag, sidebarEmbedCode(query))
			container.AppendChild(newDataTag(dtDBEmbed, dbEmbedToString(embeds.Last())))
			tbl.ReplaceWith(container)
			xhtml.UnnestChildren(container)

		case "metadata", "info":
			processMetadata(tbl.Cells, &metadata)
			tbl.RemoveFromParent()

		case "comment", "ignore", "note":
			tbl.RemoveFromParent()

		case "table":
			row := xhtml.Closest(tbl.At(0, 0), xhtml.WithAtom(atom.Tr))
			row.Parent.RemoveChild(row)

		case "card":
			container := xhtml.New("div")
			// Case card needs to:
			body := strings.TrimSpace(markdownify(tbl.ValueOrNext("body")))
			attrs := map[string]string{
				"hed": xhtml.TextContent(cmp.Or(
					tbl.Value("hed"), tbl.Value("head"), tbl.Value("headline"))),
				"timestamp": xhtml.Attr(
					xhtml.Select(tbl.Value("time"), xhtml.WithAtom(atom.Time)),
					"datetime"),
				"image": cmp.Or(
					xhtml.TextContent(tbl.Value("path")),
					xhtml.TextContent(tbl.Value("image path")),
					xhtml.TextContent(tbl.Value("image"))),
				"image-credit":      xhtml.TextContent(tbl.Value("image credit")),
				"image-description": xhtml.TextContent(tbl.Value("image description")),
			}
			maps.DeleteFunc(attrs, func(k, v string) bool {
				return v == ""
			})
			// 1. create a shortcode for spl
			{
				s := shortcode.New("card", stringx.FlattenMap(attrs)...)
				var buf strings.Builder
				buf.Grow(len(s) + len(body) + len("\n\n{{</card>}}"))
				buf.WriteString(s)
				if body != "" {
					buf.WriteString("\n")
					buf.WriteString(body)
					buf.WriteString("\n")
				}
				buf.WriteString("{{</card>}}")
				container.AppendChild(newDataTag(dtSpotlightText, buf.String()))
			}
			// 2. create some text for partners
			{
				div := xhtml.New("div")
				div.AppendChild(xhtml.New("hr"))
				if attrs["hed"] != "" {
					h2 := xhtml.New("h2")
					xhtml.AppendText(h2, attrs["hed"])
					div.AppendChild(h2)
				}

				if t := xhtml.Select(tbl.Value("time"), xhtml.WithAtom(atom.Time)); t != nil {
					h3 := xhtml.New("h3")
					h3.AppendChild(xhtml.Clone(t))
					div.AppendChild(h3)
				}
				if body := tbl.ValueOrNext("body"); xhtml.TextContent(body) != "" {
					xhtml.AdoptChildren(div, xhtml.Clone(body))
				}
				div.AppendChild(xhtml.New("hr"))
				data := newDataTag(dtPartnerText, xhtml.InnerHTMLBlocks(div))
				container.AppendChild(data)
			}

			// 3. create a partner-photo if necessary
			if attrs["image"] != "" {
				imageEmbed := db.EmbedImage{
					Path:        attrs["image"],
					Credit:      attrs["image-credit"],
					Description: attrs["image-description"],
					Kind:        "partner",
				}
				embeds.AppendImage(imageEmbed)
				container.AppendChild(newDataTag(dtDBEmbed, dbEmbedToString(embeds.Last())))
			}
			tbl.ReplaceWith(container)
			xhtml.UnnestChildren(container)

		case "toc", "table of contents":
			toc := processToc(docHTML, tbl.Cells)
			embeds.Append(db.ToCEmbedTag, toc)
			data := newDataTag(dtDBEmbed, dbEmbedToString(embeds.Last()))
			tbl.ReplaceWith(data)

		default:
			warnings = append(warnings, fmt.Sprintf(
				"Table #%d has unrecognized type: %q", tableN, label,
			))
			tbl.RemoveFromParent()
		}
	}
	if openGroup != "" {
		warnings = append(warnings, fmt.Sprintf(
			"%s has no end table, so it was closed after its last photo", openGroup))
		closeGroup()
	}

	intermediateDoc = must.Get(blocko.Minify(xhtml.ToBuffer(docHTML)))

	blocko.MergeSiblings(intermediateDoc)
	blocko.RemoveEmptyP(intermediateDoc)
	blocko.RemoveMarks(intermediateDoc)

	// Warn about fake headings
	for n := range intermediateDoc.ChildNodes() {
		// <p> with only b/i/strong/em for a child
		if n.DataAtom != atom.P {
			continue
		}
		if n.FirstChild != nil &&
			n.FirstChild == n.LastChild &&
			slices.Contains([]atom.Atom{
				atom.B, atom.Strong,
			}, n.FirstChild.DataAtom) {
			text := stringx.Truncate(xhtml.TextContent(n), 17)
			warning := fmt.Sprintf(
				"Paragraph beginning %q looks like a header, but does not use H-tag.", text)
			warnings = append(warnings, warning)
		}
	}

	// Warn about TK in document
	tkRe := regexp.MustCompile(`(?i)\b(TK)+\b`)
	for n := range intermediateDoc.ChildNodes() {
		if !blocko.BlockElements.Contains(n.DataAtom) {
			continue
		}
		text := xhtml.TextContent(n)
		if tkRe.MatchString(text) {
			text := stringx.Truncate(text, 17)
			warning := fmt.Sprintf(
				`Text %q contains "TK". Did you mean to remove it?`, text)
			warnings = append(warnings, warning)
			break
		}
	}

	// Warn about <br>
	if n := xhtml.Select(intermediateDoc, xhtml.WithAtom(atom.Br)); n != nil {
		warnings = append(warnings,
			"Document contains <br> line breaks. Are you sure you want to use a line break? In Google Docs, select View > Show non-printing characters to see them.")
	}

	return
}

var groupShortcodes = map[string]string{
	"gallery":      "photo-slider",
	"side-by-side": "side-by-side",
}

func followsNode(prev, n *html.Node) bool {
	for sib := n.PrevSibling; sib != nil; sib = sib.PrevSibling {
		if sib == prev {
			return true
		}
		if !stringx.IsWhitespace(xhtml.TextContent(sib)) {
			return false
		}
	}
	return false
}

func sidebarEmbedCode(query []string) string {
	pairs := make([]string, 0, len(query)/2)
	for i := 0; i+1 < len(query); i += 2 {
		if query[i+1] != "" {
			pairs = append(pairs, url.QueryEscape(query[i])+"="+url.QueryEscape(query[i+1]))
		}
	}
	src := "https://www.spotlightpa.org/embeds/sidebar/?" + strings.Join(pairs, "&")
	return `<script src="https://www.spotlightpa.org/embed.js" async></script>` +
		`<div data-spl-embed-version="1" data-spl-src="` + html.EscapeString(src) + `"></div>`
}

func labelSide(label string) string {
	for _, side := range []string{"left", "right"} {
		if strings.HasSuffix(label, side) {
			return side
		}
	}
	return ""
}

func markdownify(n *html.Node) string {
	n = xhtml.Clone(n)
	blocko.MergeSiblings(n)
	blocko.RemoveEmptyP(n)
	blocko.RemoveMarks(n)
	return blocko.Blockize(n)
}

func processImage(rows tableaux.Cells, kind string) (imageEmbed *db.EmbedImage) {
	var width, height int
	if w := xhtml.TextContent(rows.Value("width")); w != "" {
		width, _ = strconv.Atoi(w)
	}
	if h := xhtml.TextContent(rows.Value("height")); h != "" {
		height, _ = strconv.Atoi(h)
	}
	return &db.EmbedImage{
		Credit:  xhtml.TextContent(rows.Value("credit")),
		Caption: xhtml.TextContent(rows.Value("caption")),
		Description: cmp.Or(
			xhtml.TextContent(rows.Value("description")),
			xhtml.TextContent(rows.Value("alt")),
		),
		Width:        width,
		Height:       height,
		Kind:         kind,
		Focus:        xhtml.TextContent(rows.Value("focus")),
		Path:         xhtml.TextContent(rows.Value("path")),
		Size:         xhtml.TextContent(rows.Value("size")),
		CaptionStyle: strings.ToLower(xhtml.TextContent(rows.Value("caption style"))),
	}
}

func processMetadata(rows tableaux.Cells, metadata *db.GDocsMetadata) {
	metadata.InternalID = cmp.Or(
		xhtml.TextContent(rows.Value("slug")),
		xhtml.TextContent(rows.Value("internal id")),
		metadata.InternalID,
	)
	metadata.Byline = cmp.Or(
		xhtml.TextContent(rows.Value("byline")),
		xhtml.TextContent(rows.Value("authors")),
		xhtml.TextContent(rows.Value("author")),
		xhtml.TextContent(rows.Value("by")),
	)
	if strings.HasPrefix(metadata.Byline, "By ") ||
		strings.HasPrefix(metadata.Byline, "by ") {
		metadata.Byline = metadata.Byline[3:]
	}
	metadata.Budget = xhtml.TextContent(rows.ValueOrNext("budget"))
	metadata.Hed = cmp.Or(
		xhtml.TextContent(rows.Value("hed")),
		xhtml.TextContent(rows.Value("title")),
		xhtml.TextContent(rows.Value("headline")),
		xhtml.TextContent(rows.Value("hedline")),
	)
	metadata.Description = cmp.Or(
		xhtml.TextContent(rows.Value("seo description")),
		xhtml.TextContent(rows.Value("description")),
		xhtml.TextContent(rows.Value("desc")),
	)
	metadata.LedeImageCredit = cmp.Or(
		xhtml.TextContent(rows.Value("lede image credit")),
		xhtml.TextContent(rows.Value("lead image credit")),
		xhtml.TextContent(rows.Value("credit")),
	)
	metadata.LedeImageCaption = cmp.Or(
		xhtml.TextContent(rows.Value("lede image caption")),
		xhtml.TextContent(rows.Value("lead image caption")),
		xhtml.TextContent(rows.Value("caption")),
	)
	metadata.LedeImageDescription = cmp.Or(
		xhtml.TextContent(rows.Value("lede image description")),
		xhtml.TextContent(rows.Value("lead image description")),
		xhtml.TextContent(rows.Value("lede image alt")),
		xhtml.TextContent(rows.Value("lead image alt")),
		xhtml.TextContent(rows.Value("alt")),
	)
	metadata.URLSlug = cmp.Or(
		xhtml.TextContent(rows.Value("url")),
		xhtml.TextContent(rows.Value("keywords")),
	)
	metadata.URLSlug = strings.TrimRight(metadata.URLSlug, "/")
	if _, s, ok := strings.CutLast(metadata.URLSlug, "/"); ok {
		metadata.URLSlug = s
	}
	metadata.URLSlug = stringx.SlugifyURL(metadata.URLSlug)

	metadata.Blurb = cmp.Or(
		xhtml.TextContent(rows.Value("blurb")),
		xhtml.TextContent(rows.Value("summary")),
	)
	metadata.LinkTitle = cmp.Or(
		xhtml.TextContent(rows.Value("link title")),
	)
	metadata.SEOTitle = cmp.Or(
		xhtml.TextContent(rows.Value("seo hed")),
		xhtml.TextContent(rows.Value("seo title")),
		xhtml.TextContent(rows.Value("seo headline")),
		xhtml.TextContent(rows.Value("seo hedline")),
	)
	metadata.OGTitle = cmp.Or(
		xhtml.TextContent(rows.Value("facebook hed")),
		xhtml.TextContent(rows.Value("facebook title")),
	)
	metadata.TwitterTitle = cmp.Or(
		xhtml.TextContent(rows.Value("twitter hed")),
		xhtml.TextContent(rows.Value("twitter title")),
	)
	metadata.Eyebrow = cmp.Or(
		xhtml.TextContent(rows.Value("eyebrow")),
		xhtml.TextContent(rows.Value("kicker")),
		xhtml.TextContent(rows.Value("topic")),
	)

	metadata.LedeImage = cmp.Or(
		xhtml.TextContent(rows.Value("lede image path")),
		xhtml.TextContent(rows.Value("lead image path")),
		xhtml.TextContent(rows.Value("path")),
	)
	metadata.Layout = xhtml.TextContent(rows.Value("layout"))
}

func processToc(doc *html.Node, rows tableaux.Cells) string {
	type header struct {
		text  string
		id    string
		depth int
	}
	var headers []header
	for n := range doc.Descendants() {
		switch n.DataAtom {
		case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		default:
			continue
		}
		id := fmt.Sprintf("spl-heading-%d", len(headers)+1)
		xhtml.SetAttr(n, "id", id)
		depth := int(n.Data[1] - '0')
		headers = append(headers, header{xhtml.TextContent(n), id, depth})
	}
	container := xhtml.New("div")
	h3 := xhtml.New("h3")
	xhtml.AppendText(h3, cmp.Or(
		xhtml.TextContent(rows.At(0, 1)),
		xhtml.TextContent(rows.At(1, 0)),
		"Table of Contents",
	))
	container.AppendChild(h3)
	ul := xhtml.New("ul")
	container.AppendChild(ul)
	currentUl := ul
	lastDepth := 7    // Past H6, the maximum possible depth
	const limit = 100 // Effectively disable this for now
	n := 0
	for _, h := range headers {
		n++
		if n >= limit {
			li := xhtml.New("li")
			xhtml.AppendText(li, "More…")
			currentUl.AppendChild(li)
			break
		}
		// If this one is deeper or less deep than its predecessor,
		// add and remove ULs as needed
		d := h.depth
		for lastDepth > d {
			// If its out of order, just try to cope
			currentUl = cmp.Or(
				xhtml.Closest(currentUl.Parent, xhtml.WithAtom(atom.Ul)),
				currentUl,
			)
			d++
		}
		for lastDepth < d {
			newUl := xhtml.New("ul")
			lastLi := xhtml.LastChildOrNew(currentUl, "li")
			lastLi.AppendChild(newUl)
			currentUl = newUl
			d--
		}
		li := xhtml.New("li")
		p := xhtml.New("p")
		link := xhtml.New("a", "href", "#"+h.id)
		xhtml.AppendText(link, h.text)
		p.AppendChild(link)
		li.AppendChild(p)
		currentUl.AppendChild(li)
		lastDepth = h.depth
	}

	return xhtml.InnerHTML(container)
}
