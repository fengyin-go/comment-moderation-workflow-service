package handler

import (
	"net/http"

	"commentmod/pkg/httpx"
)

func (s *Server) registerVoteRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/comments/{id}/vote", s.voteComment)
	mux.HandleFunc("DELETE /api/comments/{id}/vote", s.unvoteComment)
	mux.HandleFunc("GET /api/comments/{id}/votes", s.commentVotes)
	mux.HandleFunc("GET /api/comments/{id}/vote-summary", s.voteSummary)
}

type voteRequest struct {
	UserID string `json:"user_id"`
	Value  int    `json:"value"`
}

func (s *Server) voteComment(w http.ResponseWriter, r *http.Request) {
	var req voteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	v, err := s.svc.Vote(r.PathValue("id"), req.UserID, req.Value)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}

func (s *Server) unvoteComment(w http.ResponseWriter, r *http.Request) {
	var req voteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if err := s.svc.Unvote(r.PathValue("id"), req.UserID); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) commentVotes(w http.ResponseWriter, r *http.Request) {
	votes, err := s.svc.ListCommentVotes(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, votes)
}

func (s *Server) voteSummary(w http.ResponseWriter, r *http.Request) {
	sum, err := s.svc.GetVoteSummary(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sum)
}
