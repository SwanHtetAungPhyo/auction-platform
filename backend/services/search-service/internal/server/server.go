package server

import "search-service/internal/repo"

// TODO: after buf generate, add:
//   var _ searchV1.SearchServiceServer = (*SearchServer)(nil)

type SearchServer struct {
	store *repo.Store
}

func NewSearchServer(s *repo.Store) *SearchServer {
	return &SearchServer{store: s}
}
