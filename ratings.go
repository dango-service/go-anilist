package anilist

import (
	"context"
	"fmt"
)

const getRatingQuery = `query ($userId: Int, $mediaId: Int) {
  MediaList(userId: $userId, mediaId: $mediaId) {
    id
    mediaId
    status
    progress
    progressVolumes
    score(format: POINT_100)
  }
}`

const setRatingMutation = `mutation ($mediaId: Int, $scoreRaw: Int) {
  SaveMediaListEntry(mediaId: $mediaId, scoreRaw: $scoreRaw) {
    id
    mediaId
    status
    progress
    progressVolumes
    score(format: POINT_100)
  }
}`

// GetRating reads a list entry with Score always expressed on a 0..100 scale,
// independently of the user's preferred score format. [DOC-ANILIST]
func (s *MediaListService) GetRating(ctx context.Context, userID, mediaID int) (*MediaListEntry, *Response, error) {
	var data struct {
		MediaList *MediaListEntry `json:"MediaList"`
	}
	resp, err := s.client.doGraphQL(ctx, getRatingQuery, map[string]interface{}{"userId": userID, "mediaId": mediaID}, &data)
	if err != nil {
		return nil, resp, fmt.Errorf("anilist: get rating (media %d): %w", mediaID, err)
	}
	if data.MediaList == nil {
		return nil, resp, fmt.Errorf("anilist: get rating (media %d): %w", mediaID, ErrNotFound)
	}
	return data.MediaList, resp, nil
}

// SetRating writes only the score in 0..100 units; zero clears it. The returned
// entry's Score uses the same scale. [DOC-ANILIST]
func (s *MediaListService) SetRating(ctx context.Context, mediaID, scoreRaw int) (*MediaListEntry, *Response, error) {
	if mediaID <= 0 || scoreRaw < 0 || scoreRaw > 100 {
		return nil, nil, fmt.Errorf("anilist: set rating: media ID and raw score are invalid")
	}
	var data struct {
		Entry *MediaListEntry `json:"SaveMediaListEntry"`
	}
	resp, err := s.client.doGraphQL(ctx, setRatingMutation, map[string]interface{}{"mediaId": mediaID, "scoreRaw": scoreRaw}, &data)
	if err != nil {
		return nil, resp, fmt.Errorf("anilist: set rating (media %d): %w", mediaID, err)
	}
	if data.Entry == nil {
		return nil, resp, fmt.Errorf("anilist: set rating (media %d): response has no list entry", mediaID)
	}
	return data.Entry, resp, nil
}
