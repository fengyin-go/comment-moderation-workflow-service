package store

import (
	"errors"
	"testing"

	"commentmod/internal/model"
)

func TestVoteCRUD(t *testing.T) {
	s := NewMemoryStore()
	v := &model.CommentVote{ID: "v1", CommentID: "cm1", UserID: "u1", Value: model.VoteUp}
	if err := s.CreateVote(v); err != nil {
		t.Fatalf("create: %v", err)
	}
	// 同用户对同评论重复投票冲突
	if err := s.CreateVote(&model.CommentVote{ID: "v2", CommentID: "cm1", UserID: "u1", Value: model.VoteDown}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expect conflict, got %v", err)
	}
	// 不同用户不冲突
	if err := s.CreateVote(&model.CommentVote{ID: "v3", CommentID: "cm1", UserID: "u2", Value: model.VoteDown}); err != nil {
		t.Fatalf("create v3: %v", err)
	}
	// 按用户查询
	got, err := s.GetVoteByUser("cm1", "u1")
	if err != nil || got.ID != "v1" {
		t.Fatalf("get by user: %v", err)
	}
	if _, err := s.GetVoteByUser("cm1", "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found, got %v", err)
	}
	// 列表
	if len(s.ListVotes()) != 2 {
		t.Fatalf("list len = %d, want 2", len(s.ListVotes()))
	}
	// 更新
	v.Value = model.VoteDown
	if err := s.UpdateVote(v); err != nil {
		t.Fatalf("update: %v", err)
	}
	// 删除
	if err := s.DeleteVote("v1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetVoteByUser("cm1", "u1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found after delete, got %v", err)
	}
	// 删除不存在的
	if err := s.DeleteVote("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found, got %v", err)
	}
	// 更新不存在的
	if err := s.UpdateVote(&model.CommentVote{ID: "nope"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found, got %v", err)
	}
}
