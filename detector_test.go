package feedparsers_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"

	"github.com/dsh2dsh/feedparsers"
)

func TestDetectFeedType(t *testing.T) {
	feedTypeTests := []struct {
		file     string
		expected feedparsers.FeedType
	}{
		{"atom03_feed.xml", feedparsers.FeedTypeAtom},
		{"atom10_feed.xml", feedparsers.FeedTypeAtom},
		{"rss_feed.xml", feedparsers.FeedTypeRSS},
		{"rss_feed_bom.xml", feedparsers.FeedTypeRSS},
		{"rss_feed_leading_spaces.xml", feedparsers.FeedTypeRSS},
		{"rdf_feed.xml", feedparsers.FeedTypeRSS},
		{"unknown_feed.xml", feedparsers.FeedTypeUnknown},
		{"empty_feed.xml", feedparsers.FeedTypeUnknown},
		{"json10_feed.json", feedparsers.FeedTypeJSON},
	}

	for _, test := range feedTypeTests {
		fmt.Printf("Testing %s... ", test.file)

		// Get feed content
		path := "testdata/parser/" + test.file
		f, _ := os.ReadFile(path)

		// Get actual value
		actual := feedparsers.DetectFeedType(bytes.NewReader(f))

		if assert.Equal(t, test.expected, actual, "Feed file %s did not match expected type %d", test.file, test.expected) {
			fmt.Printf("OK\n")
		} else {
			fmt.Printf("Failed\n")
		}
	}
}

// Examples

func ExampleDetectFeedType() {
	feedData := `<rss version="2.0">
<channel>
<title>Sample Feed</title>
</channel>
</rss>`
	feedType := feedparsers.DetectFeedType(strings.NewReader(feedData))
	if feedType == feedparsers.FeedTypeRSS {
		fmt.Println("Wow! This is an RSS feed!")
	}
}

// A reader that fails mid-stream must yield FeedTypeUnknown, not a type guessed
// from the partial prefix (issue #311).
func TestDetectFeedType_ReaderError(t *testing.T) {
	r := io.MultiReader(strings.NewReader(`<rss version="2.0"></rss>`),
		iotest.ErrReader(errors.New("boom")))
	assert.Equal(t, feedparsers.FeedTypeUnknown, feedparsers.DetectFeedType(r))
}
