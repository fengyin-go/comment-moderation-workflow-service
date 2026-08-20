package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"commentmod/internal/config"
	"commentmod/internal/service"
	"commentmod/internal/store"
	"commentmod/pkg/httpx"
	"commentmod/pkg/logger"
)

func newTestServer() *Server {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	svc := service.New(store.NewMemoryStore(), log, cfg)
	return NewServer(svc, log, cfg)
}

func doJSON(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func decodeBody(t *testing.T, rr *httptest.ResponseRecorder, dst interface{}) {
	t.Helper()
	if err := json.Unmarshal(rr.Body.Bytes(), dst); err != nil {
		t.Fatalf("decode response: %v, body=%s", err, rr.Body.String())
	}
}

func TestCreateAndPublishContent(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	rr := doJSON(t, h, "POST", "/api/contents", `{"title":"文章","body":"正文","author_id":"u1"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create content code = %d", rr.Code)
	}
	var resp struct {
		Data struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	decodeBody(t, rr, &resp)
	if resp.Data.ID == "" || resp.Data.Status != "draft" {
		t.Fatalf("created content = %+v", resp.Data)
	}

	// 发布
	rr = doJSON(t, h, "POST", "/api/contents/"+resp.Data.ID+"/publish", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("publish code = %d", rr.Code)
	}
	var pub struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	decodeBody(t, rr, &pub)
	if pub.Data.Status != "published" {
		t.Fatalf("published status = %s", pub.Data.Status)
	}
}

func TestCreateCommentAutoReview(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	rr := doJSON(t, h, "POST", "/api/contents", `{"title":"a","body":"b","author_id":"u1","status":"published"}`)
	var c struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &c)

	// 无规则 -> approved
	rr = doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+c.Data.ID+`","author_id":"u2","body":"正常"}`)
	var cm struct {
		Data struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	decodeBody(t, rr, &cm)
	if cm.Data.Status != "approved" {
		t.Fatalf("comment status = %s, want approved", cm.Data.Status)
	}

	// 加 block 规则
	doJSON(t, h, "POST", "/api/rules", `{"name":"广告","type":"keyword","pattern":"广告","action":"block","enabled":true}`)
	rr = doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+c.Data.ID+`","author_id":"u2","body":"广告内容"}`)
	decodeBody(t, rr, &cm)
	if cm.Data.Status != "rejected" {
		t.Fatalf("comment status = %s, want rejected", cm.Data.Status)
	}
}

func TestReviewCommentFlow(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	doJSON(t, h, "POST", "/api/rules", `{"name":"待审","type":"keyword","pattern":"待审","action":"flag","enabled":true}`)
	rr := doJSON(t, h, "POST", "/api/contents", `{"title":"a","body":"b","author_id":"u1","status":"published"}`)
	var c struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &c)

	rr = doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+c.Data.ID+`","author_id":"u2","body":"待审评论"}`)
	var cm struct {
		Data struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	decodeBody(t, rr, &cm)
	if cm.Data.Status != "pending" {
		t.Fatalf("status = %s, want pending", cm.Data.Status)
	}

	// 审核通过
	rr = doJSON(t, h, "POST", "/api/comments/"+cm.Data.ID+"/review", `{"reviewer_id":"admin","action":"approve","reason":"ok"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("review code = %d", rr.Code)
	}
	var reviewed struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	decodeBody(t, rr, &reviewed)
	if reviewed.Data.Status != "approved" {
		t.Fatalf("reviewed status = %s", reviewed.Data.Status)
	}

	// 审核记录
	rr = doJSON(t, h, "GET", "/api/review-records", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("list review records code = %d", rr.Code)
	}
}

func TestReportAndResolve(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	rr := doJSON(t, h, "POST", "/api/contents", `{"title":"a","body":"b","author_id":"u1","status":"published"}`)
	var c struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &c)
	rr = doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+c.Data.ID+`","author_id":"u2","body":"正常"}`)
	var cm struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &cm)

	rr = doJSON(t, h, "POST", "/api/reports", `{"comment_id":"`+cm.Data.ID+`","reporter_id":"u3","reason":"广告"}`)
	var rep struct {
		Data struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	decodeBody(t, rr, &rep)
	if rep.Data.Status != "pending" {
		t.Fatalf("report status = %s", rep.Data.Status)
	}

	rr = doJSON(t, h, "POST", "/api/reports/"+rep.Data.ID+"/resolve", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("resolve code = %d", rr.Code)
	}
	var resolved struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	decodeBody(t, rr, &resolved)
	if resolved.Data.Status != "resolved" {
		t.Fatalf("resolved status = %s", resolved.Data.Status)
	}
}

func TestVoteFlow(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	rr := doJSON(t, h, "POST", "/api/contents", `{"title":"a","body":"b","author_id":"u1","status":"published"}`)
	var c struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &c)
	rr = doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+c.Data.ID+`","author_id":"u2","body":"正常"}`)
	var cm struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &cm)

	rr = doJSON(t, h, "POST", "/api/comments/"+cm.Data.ID+"/vote", `{"user_id":"u4","value":1}`)
	if rr.Code != http.StatusCreated && rr.Code != http.StatusOK {
		t.Fatalf("vote code = %d", rr.Code)
	}
	rr = doJSON(t, h, "GET", "/api/comments/"+cm.Data.ID+"/votes", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("votes code = %d", rr.Code)
	}
}

func TestStatsEndpoint(t *testing.T) {
	s := newTestServer()
	h := s.Routes()
	rr := doJSON(t, h, "GET", "/api/stats", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("stats code = %d", rr.Code)
	}
	var stats struct {
		Data struct {
			Contents int `json:"contents"`
		} `json:"data"`
	}
	decodeBody(t, rr, &stats)
	if stats.Data.Contents != 0 {
		t.Fatalf("contents = %d, want 0", stats.Data.Contents)
	}
}

func TestNotFoundHandling(t *testing.T) {
	s := newTestServer()
	h := s.Routes()
	rr := doJSON(t, h, "GET", "/api/contents/nope", "")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("code = %d, want 404", rr.Code)
	}
}

func TestBadRequestHandling(t *testing.T) {
	s := newTestServer()
	h := s.Routes()
	rr := doJSON(t, h, "POST", "/api/contents", `{"title":"","body":"b","author_id":"u1"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code = %d, want 400", rr.Code)
	}
	var resp httpx.Response
	decodeBody(t, rr, &resp)
	if resp.Code != 400 {
		t.Fatalf("body code = %d, want 400", resp.Code)
	}
}
