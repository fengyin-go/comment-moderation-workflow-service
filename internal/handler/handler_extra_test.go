package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRuleCRUDFlow(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	rr := doJSON(t, h, "POST", "/api/rules", `{"name":"广告","type":"keyword","pattern":"广告","action":"block","enabled":true,"priority":10}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create rule code = %d", rr.Code)
	}
	var created struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &created)

	// 重名冲突
	rr = doJSON(t, h, "POST", "/api/rules", `{"name":"广告","type":"keyword","pattern":"x","action":"block","enabled":true}`)
	if rr.Code != http.StatusConflict {
		t.Fatalf("dup rule code = %d, want 409", rr.Code)
	}
	// 列表
	rr = doJSON(t, h, "GET", "/api/rules", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("list rules code = %d", rr.Code)
	}
	// 更新
	rr = doJSON(t, h, "PUT", "/api/rules/"+created.Data.ID, `{"name":"广告","type":"keyword","pattern":"推广","action":"block","enabled":false,"priority":5}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("update rule code = %d", rr.Code)
	}
	// 删除
	rr = doJSON(t, h, "DELETE", "/api/rules/"+created.Data.ID, "")
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete rule code = %d", rr.Code)
	}
	// 删除后查不到
	rr = doJSON(t, h, "GET", "/api/rules/"+created.Data.ID, "")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("get deleted rule code = %d, want 404", rr.Code)
	}
}

func TestContentArchiveAndList(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	rr := doJSON(t, h, "POST", "/api/contents", `{"title":"文章1","body":"b","author_id":"u1","status":"published"}`)
	var c struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &c)

	rr = doJSON(t, h, "POST", "/api/contents/"+c.Data.ID+"/archive", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("archive code = %d", rr.Code)
	}
	// 列表筛选 published
	rr = doJSON(t, h, "GET", "/api/contents?status=published", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("list published code = %d", rr.Code)
	}
	var list struct {
		Data struct {
			Pagination struct {
				Total int `json:"total"`
			} `json:"pagination"`
		} `json:"data"`
	}
	decodeBody(t, rr, &list)
	if list.Data.Pagination.Total != 0 {
		t.Fatalf("published total = %d, want 0", list.Data.Pagination.Total)
	}
}

func TestCommentDeleteAndReplies(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	rr := doJSON(t, h, "POST", "/api/contents", `{"title":"a","body":"b","author_id":"u1","status":"published"}`)
	var c struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &c)
	rr = doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+c.Data.ID+`","author_id":"u2","body":"主评论"}`)
	var parent struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &parent)
	// 回复
	rr = doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+c.Data.ID+`","parent_id":"`+parent.Data.ID+`","author_id":"u3","body":"回复"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("reply code = %d", rr.Code)
	}
	// 列回复
	rr = doJSON(t, h, "GET", "/api/comments/"+parent.Data.ID+"/replies", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("list replies code = %d", rr.Code)
	}
	// 删除主评论
	rr = doJSON(t, h, "DELETE", "/api/comments/"+parent.Data.ID, "")
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete comment code = %d", rr.Code)
	}
}

func TestBatchReviewEndpoint(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	doJSON(t, h, "POST", "/api/rules", `{"name":"待审","type":"keyword","pattern":"批量","action":"flag","enabled":true}`)
	rr := doJSON(t, h, "POST", "/api/contents", `{"title":"a","body":"b","author_id":"u1","status":"published"}`)
	var c struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &c)

	var ids []string
	for i := 0; i < 2; i++ {
		rr = doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+c.Data.ID+`","author_id":"u2","body":"批量评论"}`)
		var cm struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		decodeBody(t, rr, &cm)
		ids = append(ids, cm.Data.ID)
	}
	body := `{"reviewer_id":"admin","action":"approve","reason":"ok","ids":["` + ids[0] + `","` + ids[1] + `"]}`
	rr = doJSON(t, h, "POST", "/api/comments/batch-review", body)
	if rr.Code != http.StatusOK {
		t.Fatalf("batch review code = %d", rr.Code)
	}
}

func TestPaginationQuery(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	rr := doJSON(t, h, "POST", "/api/contents", `{"title":"a","body":"b","author_id":"u1","status":"published"}`)
	var c struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &c)
	for i := 0; i < 3; i++ {
		doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+c.Data.ID+`","author_id":"u2","body":"评论"}`)
	}
	rr = doJSON(t, h, "GET", "/api/comments?page=1&size=2", "")
	var list struct {
		Data struct {
			Items      []interface{} `json:"items"`
			Pagination struct {
				Page  int `json:"page"`
				Size  int `json:"size"`
				Total int `json:"total"`
			} `json:"pagination"`
		} `json:"data"`
	}
	decodeBody(t, rr, &list)
	if list.Data.Pagination.Total != 3 || len(list.Data.Items) != 2 || list.Data.Pagination.Page != 1 {
		t.Fatalf("pagination = %+v", list.Data.Pagination)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	s := newTestServer()
	h := s.Routes()
	rr := doJSON(t, h, "PUT", "/api/comments", "")
	if rr.Code != http.StatusMethodNotAllowed && rr.Code != http.StatusNotFound {
		t.Fatalf("code = %d, want 405 or 404", rr.Code)
	}
}

func TestMalformedJSON(t *testing.T) {
	s := newTestServer()
	h := s.Routes()
	req := httptest.NewRequest("POST", "/api/contents", strings.NewReader("{bad json"))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code = %d, want 400", rr.Code)
	}
}
