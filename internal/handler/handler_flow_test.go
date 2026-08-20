package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestEndToEndModerationFlow 完整业务闭环：内容发布 -> 配置规则 -> 评论自动审核 ->
// 人工审核 -> 举报 -> 点赞 -> 统计。
func TestEndToEndModerationFlow(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	// 1. 创建并发布内容
	rr := doJSON(t, h, "POST", "/api/contents", `{"title":"深度好文","body":"正文","author_id":"u1"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create content: %d", rr.Code)
	}
	var content struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &content)
	rr = doJSON(t, h, "POST", "/api/contents/"+content.Data.ID+"/publish", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("publish: %d", rr.Code)
	}

	// 2. 配置审核规则
	rr = doJSON(t, h, "POST", "/api/rules", `{"name":"广告词","type":"keyword","pattern":"广告","action":"block","enabled":true,"priority":10}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create rule: %d", rr.Code)
	}
	rr = doJSON(t, h, "POST", "/api/rules", `{"name":"待审词","type":"keyword","pattern":"待审","action":"flag","enabled":true,"priority":1}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create flag rule: %d", rr.Code)
	}

	// 3. 评论自动审核
	var normalID, adID, pendingID string
	rr = doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+content.Data.ID+`","author_id":"u2","body":"写得真好"}`)
	var cm struct {
		Data struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	decodeBody(t, rr, &cm)
	if cm.Data.Status != "approved" {
		t.Fatalf("normal comment status = %s", cm.Data.Status)
	}
	normalID = cm.Data.ID

	rr = doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+content.Data.ID+`","author_id":"u3","body":"这是广告推广"}`)
	decodeBody(t, rr, &cm)
	if cm.Data.Status != "rejected" {
		t.Fatalf("ad comment status = %s", cm.Data.Status)
	}
	adID = cm.Data.ID

	rr = doJSON(t, h, "POST", "/api/comments", `{"content_id":"`+content.Data.ID+`","author_id":"u4","body":"待审的内容"}`)
	decodeBody(t, rr, &cm)
	if cm.Data.Status != "pending" {
		t.Fatalf("pending comment status = %s", cm.Data.Status)
	}
	pendingID = cm.Data.ID

	// 4. 人工审核 pending 评论为通过
	rr = doJSON(t, h, "POST", "/api/comments/"+pendingID+"/review", `{"reviewer_id":"admin","action":"approve","reason":"没问题"}`)
	var reviewed struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	decodeBody(t, rr, &reviewed)
	if reviewed.Data.Status != "approved" {
		t.Fatalf("reviewed status = %s", reviewed.Data.Status)
	}

	// 5. 举报广告评论并处理
	rr = doJSON(t, h, "POST", "/api/reports", `{"comment_id":"`+adID+`","reporter_id":"u5","reason":"广告"}`)
	var rep struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeBody(t, rr, &rep)
	rr = doJSON(t, h, "POST", "/api/reports/"+rep.Data.ID+"/resolve", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("resolve report: %d", rr.Code)
	}

	// 6. 点赞正常评论
	rr = doJSON(t, h, "POST", "/api/comments/"+normalID+"/vote", `{"user_id":"u6","value":1}`)
	if rr.Code != http.StatusCreated && rr.Code != http.StatusOK {
		t.Fatalf("vote: %d", rr.Code)
	}

	// 7. 统计
	rr = doJSON(t, h, "GET", "/api/stats", "")
	var stats struct {
		Data struct {
			Contents int `json:"contents"`
			Comments struct {
				Total    int `json:"total"`
				Approved int `json:"approved"`
				Pending  int `json:"pending"`
				Rejected int `json:"rejected"`
			} `json:"comments"`
			Reports struct {
				Total    int `json:"total"`
				Resolved int `json:"resolved"`
			} `json:"reports"`
		} `json:"data"`
	}
	decodeBody(t, rr, &stats)
	if stats.Data.Contents != 1 {
		t.Fatalf("contents = %d, want 1", stats.Data.Contents)
	}
	if stats.Data.Comments.Total != 3 {
		t.Fatalf("comments total = %d, want 3", stats.Data.Comments.Total)
	}
	if stats.Data.Comments.Approved != 2 || stats.Data.Comments.Rejected != 1 {
		t.Fatalf("comments = %+v", stats.Data.Comments)
	}
	if stats.Data.Reports.Total != 1 || stats.Data.Reports.Resolved != 1 {
		t.Fatalf("reports = %+v", stats.Data.Reports)
	}
}

func TestListCommentsFiltered(t *testing.T) {
	s := newTestServer()
	h := s.Routes()

	doJSON(t, h, "POST", "/api/contents", `{"title":"a","body":"b","author_id":"u1","status":"published"}`)
	rr := doJSON(t, h, "GET", "/api/contents?status=published", "")
	var list struct {
		Data struct {
			Items      []interface{} `json:"items"`
			Pagination struct {
				Total int `json:"total"`
			} `json:"pagination"`
		} `json:"data"`
	}
	decodeBody(t, rr, &list)
	if list.Data.Pagination.Total != 1 {
		t.Fatalf("published contents total = %d, want 1", list.Data.Pagination.Total)
	}
}

func TestHealthViaStats(t *testing.T) {
	s := newTestServer()
	h := s.Routes()
	rr := doJSON(t, h, "GET", "/api/stats", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("stats code = %d", rr.Code)
	}
	rr2 := doJSON(t, h, "GET", "/api/stats", "")
	if rr2.Code != http.StatusOK {
		t.Fatalf("stats code2 = %d", rr2.Code)
	}
}

func TestServeMultipleRequests(t *testing.T) {
	s := newTestServer()
	h := s.Routes()
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest("GET", "/api/rules", nil)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("request %d code = %d", i, rr.Code)
		}
	}
}
