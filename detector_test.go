package feedparsers_test

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dsh2dsh/feedparsers"
)

func TestDetectFeedBytes(t *testing.T) {
	tests := []struct {
		file     string
		expected feedparsers.FeedType
	}{
		{"atom03_feed.xml", feedparsers.FeedTypeAtom},
		{"atom10_feed.xml", feedparsers.FeedTypeAtom},
		{"empty_feed.xml", feedparsers.FeedTypeUnknown},
		{"invalid.json", feedparsers.FeedTypeUnknown},
		{"json10_feed.json", feedparsers.FeedTypeJSON},
		{"rdf_feed.xml", feedparsers.FeedTypeRSS},
		{"rss_feed.xml", feedparsers.FeedTypeRSS},
		{"rss_feed_bom.xml", feedparsers.FeedTypeRSS},
		{"rss_feed_leading_spaces.xml", feedparsers.FeedTypeRSS},
		{"unknown_feed.xml", feedparsers.FeedTypeUnknown},
	}

	for _, tt := range tests {
		base := filepath.Base(tt.file)
		name := strings.TrimSuffix(base, filepath.Ext(base))

		t.Run(name, func(t *testing.T) {
			t.Logf("Testing %s ... ", base)

			// Get feed content
			b, err := os.ReadFile(path.Join("testdata", tt.file))
			require.NoError(t, err)

			got := feedparsers.DetectFeedBytes(b)
			assert.Equal(t, tt.expected, got,
				"Feed file %s did not match expected type", base)
		})
	}
}

func ExampleDetectFeedBytes() {
	data := `
<rss version="2.0">
  <channel>
    <title>Sample Feed</title>
  </channel>
</rss>`

	feedType := feedparsers.DetectFeedBytes([]byte(data))
	if feedType == feedparsers.FeedTypeRSS {
		fmt.Println("Wow! This is an RSS feed!")
	}
	// Output: Wow! This is an RSS feed!
}
