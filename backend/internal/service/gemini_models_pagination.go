package service

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// GeminiListModelsQuery holds the validated pagination options for the AI Studio
// model list. The handler never copies client authentication or arbitrary query
// parameters to the upstream request.
type GeminiListModelsQuery struct {
	pageSize  int
	pageToken string
}

func ParseGeminiListModelsQuery(pageSize, pageToken string) (GeminiListModelsQuery, error) {
	var query GeminiListModelsQuery
	if pageSize != "" {
		size, err := strconv.Atoi(pageSize)
		if err != nil || size < 0 {
			return GeminiListModelsQuery{}, errors.New("pageSize must be a non-negative integer")
		}
		query.pageSize = size
	}
	if len(pageToken) > 4096 || strings.IndexFunc(pageToken, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return GeminiListModelsQuery{}, errors.New("invalid pageToken")
	}
	query.pageToken = pageToken
	return query, nil
}

func (q GeminiListModelsQuery) values() url.Values {
	values := url.Values{}
	if q.pageSize > 0 {
		values.Set("pageSize", strconv.Itoa(q.pageSize))
	}
	if q.pageToken != "" {
		values.Set("pageToken", q.pageToken)
	}
	return values
}
