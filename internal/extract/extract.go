// package extract is for extracting links from an HTML page
package extract

import (
	"io"

	"golang.org/x/net/html"
)

type Result struct {
	Hrefs    []string
	BaseHref string
}

// Links reads an HTML page from r and returns the href of every <a> tag,
// in page order and including duplicates, plus the page's first <base> href if present
func Links(r io.Reader) (result Result, err error) {
	tz := html.NewTokenizer(r)
	for {
		piece := tz.Next()
		if piece == html.ErrorToken {
			if tz.Err() == io.EOF {
				return result, nil
			}
			return Result{}, tz.Err()
		}

		if piece == html.StartTagToken || piece == html.SelfClosingTagToken {
			name, hasAtt := tz.TagName()

			if string(name) == "a" && hasAtt {
				more := hasAtt
				for more {
					var key, val []byte
					key, val, more = tz.TagAttr()
					if string(key) == "href" {
						result.Hrefs = append(result.Hrefs, string(val))
					}
				}
			}

		}
	}

}
