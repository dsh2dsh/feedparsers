package rss

import (
	"iter"
	"strconv"
	"strings"
	"time"

	"github.com/dsh2dsh/feedparsers/atom"
	"github.com/dsh2dsh/feedparsers/ext"
	"github.com/dsh2dsh/feedparsers/internal/date"
	ijson "github.com/dsh2dsh/feedparsers/internal/json"
	"github.com/dsh2dsh/feedparsers/internal/parsers"
)

// Feed is an RSS Feed
type Feed struct {
	Title               string       `json:"title,omitempty"`
	Links               []string     `json:"links,omitempty"`
	AtomLinks           []*atom.Link `json:"atomLinks,omitempty"`
	Description         string       `json:"description,omitempty"`
	Language            string       `json:"language,omitempty"`
	Copyright           string       `json:"copyright,omitempty"`
	ManagingEditor      string       `json:"managingEditor,omitempty"`
	WebMaster           string       `json:"webMaster,omitempty"`
	PubDate             string       `json:"pubDate,omitempty"`
	PubDateParsed       *time.Time   `json:"pubDateParsed,omitempty"`
	LastBuildDate       string       `json:"lastBuildDate,omitempty"`
	LastBuildDateParsed *time.Time   `json:"lastBuildDateParsed,omitempty"`
	Categories          []*Category  `json:"categories,omitempty"`
	Generator           string       `json:"generator,omitempty"`
	Docs                string       `json:"docs,omitempty"`
	TTL                 string       `json:"ttl,omitempty"`
	Image               *Image       `json:"image,omitempty"`
	Rating              string       `json:"rating,omitempty"`
	SkipHours           []string     `json:"skipHours,omitempty"`
	SkipDays            []string     `json:"skipDays,omitempty"`
	Cloud               *Cloud       `json:"cloud,omitempty"`
	TextInput           *TextInput   `json:"textInput,omitempty"`
	Items               []*Item      `json:"items,omitempty"`
	Version             string       `json:"version,omitempty"`

	Atom       *atom.Feed               `json:"atomExt,omitempty"`
	DublinCore *ext.DublinCoreExtension `json:"dcExt,omitempty"`
	ITunes     *ext.ITunesFeedExtension `json:"itunesExt,omitempty"`
	Media      *ext.Media               `json:"media,omitempty"`

	Extensions ext.Extensions `json:"extensions,omitempty"`
}

// Image is an image that represents the feed
type Image struct {
	URL         string `json:"url,omitempty"`
	Link        string `json:"link,omitempty"`
	Title       string `json:"title,omitempty"`
	Width       string `json:"width,omitempty"`
	Height      string `json:"height,omitempty"`
	Description string `json:"description,omitempty"`
}

// Category is category metadata for Feeds and Entries
type Category struct {
	Domain string `json:"domain,omitempty"`
	Value  string `json:"value,omitempty"`
}

// TextInput specifies a text input box that
// can be displayed with the channel
type TextInput struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Name        string `json:"name,omitempty"`
	Link        string `json:"link,omitempty"`
}

// Cloud allows processes to register with a
// cloud to be notified of updates to the channel,
// implementing a lightweight publish-subscribe protocol
// for RSS feeds
type Cloud struct {
	Domain            string `json:"domain,omitempty"`
	Port              string `json:"port,omitempty"`
	Path              string `json:"path,omitempty"`
	RegisterProcedure string `json:"registerProcedure,omitempty"`
	Protocol          string `json:"protocol,omitempty"`
}

func (self *Feed) String() string {
	s, _ := ijson.MarshalString(self)
	return s
}

func (self *Feed) GetTitle() string {
	switch {
	case self.Title != "":
		return self.Title
	case self.DublinCore != nil:
		return self.DublinCore.Title
	}
	return ""
}

func (self *Feed) GetDescription() string {
	switch {
	case self.Description != "":
		return self.Description
	case self.ITunes != nil && self.ITunes.Summary != "":
		return self.ITunes.Summary
	}
	return ""
}

func (self *Feed) Link() string {
	if len(self.Links) != 0 {
		return self.Links[0]
	}

	for _, l := range self.AtomLinks {
		if l.Rel == "" || l.Rel == "alternate" {
			return l.Href
		}
	}
	return ""
}

func (self *Feed) FeedLink() (link string) {
	for _, l := range self.AtomLinks {
		if l.Rel == "self" {
			return l.Href
		}
	}
	return ""
}

func (self *Feed) LinkSeq() iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, link := range self.Links {
			if !yield(link) {
				return
			}
		}

		for _, link := range self.AtomLinks {
			switch link.Rel {
			case "", "alternate", "self":
				if !yield(link.Href) {
					return
				}
			}
		}
	}
}

func (self *Feed) GetUpdated() string {
	switch {
	case self.LastBuildDate != "":
		return self.LastBuildDate
	case self.DublinCore != nil:
		return self.DublinCore.Date
	}
	return ""
}

func (self *Feed) GetUpdatedParsed() *time.Time {
	if self.LastBuildDateParsed != nil {
		return self.LastBuildDateParsed
	}

	if self.DublinCore == nil || self.DublinCore.Date == "" {
		return nil
	}

	if date, err := date.Parse(self.DublinCore.Date); err == nil {
		return &date
	}
	return nil
}

func (self *Feed) GetAuthor() (name, address string, ok bool) {
	switch {
	case self.ManagingEditor != "":
		name, address = parsers.ParseNameAddress(self.ManagingEditor)
		return name, address, true
	case self.WebMaster != "":
		name, address = parsers.ParseNameAddress(self.WebMaster)
		return name, address, true
	}

	if self.DublinCore != nil {
		switch {
		case self.DublinCore.Author != "":
			name, address = parsers.ParseNameAddress(self.DublinCore.Author)
			return name, address, true
		case self.DublinCore.Creator != "":
			name, address = parsers.ParseNameAddress(self.DublinCore.Creator)
			return name, address, true
		}
	}

	if self.ITunes != nil {
		switch {
		case self.ITunes.Author != "":
			name, address = parsers.ParseNameAddress(self.ITunes.Author)
			return name, address, true
		case self.ITunes.Owner != nil:
			owner := self.ITunes.Owner
			return owner.Name, owner.Email, true
		}
	}
	return name, address, false
}

func (self *Feed) GetLanguage() string {
	switch {
	case self.Language != "":
		return self.Language
	case self.DublinCore != nil:
		return self.DublinCore.Language
	}
	return ""
}

func (self *Feed) GetImage() *Image {
	if self.Image != nil {
		return self.Image
	}

	if self.ITunes != nil && self.ITunes.Image != "" {
		return &Image{URL: self.ITunes.Image}
	}

	if self.Media == nil {
		return nil
	}

	for _, c := range self.Media.Contents {
		hasImage := strings.HasPrefix(c.Type, "image/") || c.Medium == "image"
		if hasImage {
			return &Image{URL: c.URL}
		}
	}
	return nil
}

func (self *Feed) GetCopyright() string {
	switch {
	case self.Copyright != "":
		return self.Copyright
	case self.DublinCore != nil:
		return self.DublinCore.Rights
	}
	return ""
}

func (self *Feed) AllCategories() iter.Seq[string] {
	return self.categoriesIter
}

func (self *Feed) categoriesIter(yield func(string) bool) {
	for _, c := range self.Categories {
		if !yield(c.Value) {
			return
		}
	}

	if itunes := self.ITunes; itunes != nil {
		if itunes.Keywords != "" {
			for s := range strings.SplitSeq(itunes.Keywords, ",") {
				if s = strings.TrimSpace(s); s == "" {
					continue
				}
				if !yield(s) {
					return
				}
			}
		}

		for _, c := range itunes.Categories {
			if !yield(c.Text) {
				return
			}
			if s := c.Subcategory; s != nil {
				if !yield(s.Text) {
					return
				}
			}
		}
	}

	if dc := self.DublinCore; dc != nil && dc.Subject != "" {
		if !yield(dc.Subject) {
			return
		}
	}

	if media := self.Media; media != nil {
		for s := range media.AllCategories() {
			if !yield(s) {
				return
			}
		}
	}
}

func (self *Feed) GetTTL() int {
	if self.TTL == "" {
		return 0
	}

	ttl, err := strconv.Atoi(self.TTL)
	if err != nil {
		return 0
	}
	return ttl
}

// Item is an RSS Item
type Item struct {
	Title         string       `json:"title,omitempty"`
	Links         []string     `json:"links,omitempty"`
	AtomLinks     []*atom.Link `json:"atomLinks,omitempty"`
	Description   string       `json:"description,omitempty"`
	Content       string       `json:"content,omitempty"`
	Author        string       `json:"author,omitempty"`
	Categories    []*Category  `json:"categories,omitempty"`
	Comments      string       `json:"comments,omitempty"`
	Enclosure     *Enclosure   `json:"enclosure,omitempty"`
	GUID          *GUID        `json:"guid,omitempty"`
	PubDate       string       `json:"pubDate,omitempty"`
	PubDateParsed *time.Time   `json:"pubDateParsed,omitempty"`
	Source        *Source      `json:"source,omitempty"`

	Atom       *atom.Entry              `json:"atomExt,omitempty"`
	DublinCore *ext.DublinCoreExtension `json:"dcExt,omitempty"`
	ITunes     *ext.ITunesItemExtension `json:"itunesExt,omitempty"`
	Media      *ext.Media               `json:"media,omitempty"`

	Extensions ext.Extensions `json:"extensions,omitempty"`
}

// Enclosure is a media object that is attached to
// the item
type Enclosure struct {
	URL    string `json:"url,omitempty"`
	Length string `json:"length,omitempty"`
	Type   string `json:"type,omitempty"`
}

// GUID is a unique identifier for an item
type GUID struct {
	Value       string `json:"value,omitempty"`
	IsPermalink string `json:"isPermalink,omitempty"`
}

// Source contains feed information for another
// feed if a given item came from that feed
type Source struct {
	Title string `json:"title,omitempty"`
	URL   string `json:"url,omitempty"`
}

func (self *Item) GetTitle() string {
	switch {
	case self.Title != "":
		return self.Title
	case self.DublinCore != nil:
		return self.DublinCore.Title
	}
	return ""
}

func (self *Item) GetContent() string {
	switch {
	case self.Content != "":
		return self.Content
	case self.Atom != nil && self.Atom.Content != nil:
		return self.Atom.Content.Value
	}
	return ""
}

func (self *Item) GetDescription() string {
	switch {
	case self.Description != "":
		return self.Description
	case self.DublinCore != nil && self.DublinCore.Description != "":
		return self.DublinCore.Description
	case self.Atom != nil && self.Atom.Summary != "":
		return self.Atom.Summary
	}

	if self.ITunes != nil {
		switch {
		case self.ITunes.Summary != "":
			return self.ITunes.Summary
		case self.ITunes.Subtitle != "":
			return self.ITunes.Subtitle
		}
	}

	if self.Media != nil {
		return self.Media.Description()
	}
	return ""
}

func (self *Item) GetUpdated() string {
	switch {
	case self.DublinCore != nil && self.DublinCore.Date != "":
		return self.DublinCore.Date
	case self.Atom != nil && self.Atom.Updated != "":
		return self.Atom.Updated
	}
	return ""
}

func (self *Item) GetUpdatedParsed() *time.Time {
	if self.DublinCore != nil && self.DublinCore.Date != "" {
		pubDateParsed, err := date.Parse(self.DublinCore.Date)
		if err == nil {
			return &pubDateParsed
		}
	}

	if self.Atom != nil {
		return self.Atom.UpdatedParsed
	}
	return nil
}

func (self *Item) GetPublished() string {
	switch {
	case self.PubDate != "":
		return self.PubDate
	case self.DublinCore != nil && self.DublinCore.Date != "":
		return self.DublinCore.Date
	case self.Atom != nil && self.Atom.Published != "":
		return self.Atom.Published
	}
	return ""
}

func (self *Item) GetPublishedParsed() *time.Time {
	if self.PubDateParsed != nil {
		return self.PubDateParsed
	}

	if self.DublinCore != nil && self.DublinCore.Date != "" {
		pubDateParsed, err := date.Parse(self.DublinCore.Date)
		if err == nil {
			return &pubDateParsed
		}
	}

	if self.Atom != nil {
		return self.Atom.PublishedParsed
	}
	return nil
}

func (self *Item) GetAuthor() (name, address string, ok bool) {
	if self.Author != "" {
		name, address = parsers.ParseNameAddress(self.Author)
		return name, address, true
	}

	if self.DublinCore != nil {
		switch {
		case self.DublinCore.Author != "":
			name, address = parsers.ParseNameAddress(self.DublinCore.Author)
			return name, address, true
		case self.DublinCore.Creator != "":
			name, address = parsers.ParseNameAddress(self.DublinCore.Creator)
			return name, address, true
		}
	}

	if self.ITunes != nil && self.ITunes.Author != "" {
		name, address = parsers.ParseNameAddress(self.ITunes.Author)
		return name, address, true
	}

	if self.Atom != nil {
		if person := self.Atom.GetAuthor(); person != nil {
			return person.Name, person.Email, true
		}
	}
	return name, address, false
}

func (self *Item) GetGUID() string {
	if self.GUID != nil {
		return self.GUID.Value
	}
	return ""
}

func (self *Item) ImageURL() string {
	if self.ITunes != nil && self.ITunes.Image != "" {
		return self.ITunes.Image
	}

	if self.Media != nil {
		for _, c := range self.Media.Contents {
			hasImage := strings.Contains(c.Type, "image") ||
				strings.Contains(c.Medium, "image")
			if hasImage {
				return c.URL
			}
		}
	}

	enc := self.Enclosure
	if enc != nil && strings.HasPrefix(enc.Type, "image/") {
		return enc.URL
	}
	return ""
}

func (self *Item) AllCategories() iter.Seq[string] {
	return self.categoriesIter
}

func (self *Item) categoriesIter(yield func(string) bool) {
	for _, c := range self.Categories {
		if !yield(c.Value) {
			return
		}
	}

	if itunes := self.ITunes; itunes != nil {
		if itunes.Keywords != "" {
			for s := range strings.SplitSeq(itunes.Keywords, ",") {
				if s = strings.TrimSpace(s); s == "" {
					continue
				}
				if !yield(s) {
					return
				}
			}
		}
	}

	if dc := self.DublinCore; dc != nil {
		if dc.Subject != "" {
			if !yield(dc.Subject) {
				return
			}
		}
	}

	if media := self.Media; media != nil {
		for s := range media.AllCategories() {
			if !yield(s) {
				return
			}
		}
	}

	if atom := self.Atom; atom != nil {
		for c := range atom.AllCategories() {
			if !yield(c) {
				return
			}
		}
	}
}

func (self *Item) Link() string {
	for _, s := range self.Links {
		if s != "" {
			return s
		}
	}

	for _, link := range self.AtomLinks {
		if link.Href != "" {
			switch link.Rel {
			case "", "alternate":
				return link.Href
			}
		}
	}

	if guid := self.GUID; guid != nil {
		if s := guid.IsPermalink; s == "true" || s == "" {
			return guid.Value
		}
	}
	return ""
}

func (self *Item) AllLinks() iter.Seq[string] {
	return self.linksIter
}

func (self *Item) linksIter(yield func(string) bool) {
	for _, s := range self.Links {
		if s != "" {
			if !yield(s) {
				return
			}
		}
	}

	for _, link := range self.AtomLinks {
		if link.Href != "" {
			switch link.Rel {
			case "", "alternate", "self":
				if !yield(link.Href) {
					return
				}
			}
		}
	}

	if guid := self.GUID; guid != nil {
		if s := guid.IsPermalink; s == "true" || s == "" {
			yield(guid.Value)
		}
	}
}

func (self *Item) AllEnclosures() iter.Seq[Enclosure] {
	return func(yield func(Enclosure) bool) {
		if self.Enclosure != nil && self.Enclosure.URL != "" {
			if !yield(*self.Enclosure) {
				return
			}
		}

		if self.Media == nil {
			return
		}

		for enc := range self.mediaThumbnails() {
			if !yield(enc) {
				return
			}
		}

		for enc := range self.mediaContents() {
			if !yield(enc) {
				return
			}
		}

		for enc := range self.mediaPeerLinks() {
			if !yield(enc) {
				return
			}
		}
	}
}

func (self *Item) mediaThumbnails() iter.Seq[Enclosure] {
	return func(yield func(Enclosure) bool) {
		for thumbnail := range self.Media.AllThumbnailsEx() {
			enc := Enclosure{URL: thumbnail.URL, Type: "image/*"}
			if enc.URL != "" && !yield(enc) {
				return
			}
		}
	}
}

func (self *Item) mediaContents() iter.Seq[Enclosure] {
	return func(yield func(Enclosure) bool) {
		for content := range self.Media.AllContents() {
			enc := Enclosure{
				URL:    content.URL,
				Length: content.FileSize,
				Type:   content.Type,
			}

			if enc.Type == "" {
				switch content.Medium {
				case "image":
					enc.Type = "image/*"
				case "video":
					enc.Type = "video/*"
				case "audio":
					enc.Type = "audio/*"
				default:
					enc.Type = "application/octet-stream"
				}
			}

			if enc.URL != "" && !yield(enc) {
				return
			}
		}
	}
}

func (self *Item) mediaPeerLinks() iter.Seq[Enclosure] {
	return func(yield func(Enclosure) bool) {
		for pl := range self.Media.AllPeerLinks() {
			enc := Enclosure{URL: pl.URL, Type: pl.Type}
			if enc.Type == "" {
				enc.Type = "application/octet-stream"
			}
			if enc.URL != "" && !yield(enc) {
				return
			}
		}
	}
}
