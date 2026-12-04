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
	// read the page piece by piece instead of loading it all into memory
	tz := html.NewTokenizer(r)
	for {
		piece := tz.Next()
		if piece == html.ErrorToken {
			if tz.Err() == io.EOF {
				// the page ended (EOF)
				return result, nil
			}
			// The reading failed
			return Result{}, tz.Err()
		}

		if piece == html.StartTagToken || piece == html.SelfClosingTagToken {
			name, hasAtt := tz.TagName()

			if string(name) == "a" && hasAtt {
				if val, found := hrefAtt(tz); found {
					result.Hrefs = append(result.Hrefs, val)
				}
			}
			// keep only the first <base> href, any other is ignored
			if string(name) == "base" && result.BaseHref == "" {
				if val, found := hrefAtt(tz); found {
					result.BaseHref = val
				}
			}

		}
	}

}

// hrefAtt finds the href of the tag of the given tokenizer
func hrefAtt(tz *html.Tokenizer) (string, bool) {

	for {
		key, val, more := tz.TagAttr()
		if string(key) == "href" {
			return string(val), true
		}
		if !more {
			break
		}
	}
	return "", false
}
