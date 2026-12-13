# feedparsers

[![Go](https://github.com/dsh2dsh/feedparsers/actions/workflows/go.yml/badge.svg)](https://github.com/dsh2dsh/feedparsers/actions/workflows/go.yml)
[![GoDoc](https://godoc.org/github.com/dsh2dsh/feedparsers?status.png)](https://godoc.org/github.com/dsh2dsh/feedparsers)

This project extract from [dsh2dsh/gofeed](github.com/dsh2dsh/gofeed), which is
a curated fork of [mmcdole/gofeed](https://github.com/mmcdole/gofeed) without an
AI slop.

## Changes

* Atom parser doesn't resolve relative links inside (x)html content

* Faster and less memory allocs

  Before/after:

  ```
  pkg: github.com/dsh2dsh/feedparsers/atom
  BenchmarkParse-6  262  4575805 ns/op  1399318 B/op  5145 allocs/op
  BenchmarkParse-6  338  3525674 ns/op   434490 B/op  3899 allocs/op
  ```

  ```
  pkg: github.com/dsh2dsh/feedparsers/rss
  BenchmarkParse-6  308  3884274 ns/op  1194017 B/op  3965 allocs/op
  BenchmarkParse-6  404  2953899 ns/op   324516 B/op  2847 allocs/op
  ```

* Added option to skip parsing of unknown elements and extensions.

  See `WithSkipUnknownElements`.

* Parse Youtube atom feed/entry elements `<yt:channelId>` and `<yt:videoId>`.

* Filter invalid UTF-8 and XML characters by default.

  Can be disabled with `WithStrictChars`, if parsed feed doesn't have such
  characters. Parser will work faster in this mode.

## Basic usage

### Detect feed type

``` go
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
```

### Parse RSS feed

```go
import (
  "strings"

  "github.com/dsh2dsh/feedparsers/rss"
)

feedData := `
<rss version="2.0">
  <channel>
    <webMaster>example@site.com (Example Name)</webMaster>
  </channel>
</rss>`

rssFeed, _ := rss.NewParser().Parse(strings.NewReader(feedData))
fmt.Println(rssFeed.WebMaster)
```

### Parse Atom feed

```go
import (
  "strings"

  "github.com/dsh2dsh/feedparsers/atom"
)

feedData := `
<feed xmlns="http://www.w3.org/2005/Atom">
  <subtitle>Example Atom</subtitle>
</feed>`

atomFeed, _ := atom.NewParser().Parse(strings.NewReader(feedData))
fmt.Println(atomFeed.Subtitle)
```

### Parse JSON feed

```go
import (
  "strings"

  "github.com/dsh2dsh/feedparsers/json"
)

feedData := `{
  "version":"1.0",
  "home_page_url": "https://daringfireball.net"
}`

jsonFeed, _ := json.NewParser().Parse(strings.NewReader(feedData))
fmt.Println(jsonFeed.HomePageURL)
```

## License

This project is licensed under the
[MIT License](https://raw.githubusercontent.com/dsh2dsh/feedparsers/master/LICENSE)
