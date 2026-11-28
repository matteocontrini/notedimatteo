// Package urls builds the site's URLs, so the URL scheme can change in one place.
package urls

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

func Post(number int, slug string) string {
	if slug == "" {
		return "/" + strconv.Itoa(number)
	}
	return "/" + strconv.Itoa(number) + "/" + url.PathEscape(slug)
}

// Edit returns the URL of a post's editor. The editor also saves the post to this URL.
func Edit(number int) string {
	return "/" + strconv.Itoa(number) + "/edit"
}

// EditPreview returns the URL that renders the editor's Markdown preview.
func EditPreview(number int) string {
	return Edit(number) + "/preview"
}

// EditUpload returns the URL that receives the editor's image uploads.
func EditUpload(number int) string {
	return Edit(number) + "/upload"
}

// Delete returns the URL that deletes a draft, like /670/delete.
func Delete(number int) string {
	return "/" + strconv.Itoa(number) + "/delete"
}

func Category(slug string) string {
	return "/" + url.PathEscape(slug)
}

func Tag(tag string) string {
	return "/archivio/" + url.PathEscape(tag)
}

func Month(year, month int) string {
	return fmt.Sprintf("/archivio/%d/%02d", year, month)
}

// Search returns the URL of a search's results, like /cerca?q=go.
func Search(query string) string {
	return "/cerca?q=" + url.QueryEscape(query)
}

// Page links to a page of a paginated list; the first page has no parameter.
// listURL can have a query string.
func Page(listURL string, page int) string {
	if page <= 1 {
		return listURL
	}
	separator := "?"
	if strings.Contains(listURL, "?") {
		separator = "&"
	}
	return listURL + separator + "page=" + strconv.Itoa(page)
}
