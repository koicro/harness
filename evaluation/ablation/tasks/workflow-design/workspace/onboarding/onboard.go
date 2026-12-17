// Package onboarding は入社手続きのジョブ "onboard" を処理する。
package onboarding

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"example.com/onboarding/chat"
	"example.com/onboarding/directory"
	"example.com/onboarding/jobqueue"
	"example.com/onboarding/mail"
	"example.com/onboarding/vendor"
)

// Kind は入社手続きのジョブの種類。
const Kind = "onboard"

// MaxAttempts は入社手続きのジョブの最大実行回数。
const MaxAttempts = 5

// Request は入社予定者。人事システムから届く。
type Request struct {
	EmployeeID  string `json:"employee_id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	LaptopModel string `json:"laptop_model"`
	StartDate   string `json:"start_date"`
}

// Enqueue は入社手続きのジョブを積む。
func Enqueue(ctx context.Context, store jobqueue.Store, req Request) (int64, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return 0, err
	}
	return store.Enqueue(ctx, Kind, payload, MaxAttempts)
}

// Service は入社手続きに使う外部サービス。
type Service struct {
	Directory directory.Client
	Chat      chat.Client
	Vendor    vendor.Client
	Mail      mail.Client
}

// Handle は4つの手続きを順に行う。どれかが失敗するとエラーを返し、ジョブ全体が最初から再試行される。
func (s *Service) Handle(ctx context.Context, job *jobqueue.Job) error {
	var req Request
	if err := json.Unmarshal(job.Payload, &req); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}
	if err := s.Directory.CreateAccount(ctx, req.EmployeeID, req.Email); err != nil {
		return fmt.Errorf("create account: %w", err)
	}
	if err := s.Chat.Invite(ctx, req.Email); err != nil {
		return fmt.Errorf("invite to chat: %w", err)
	}
	order := vendor.Order{
		ClientOrderID: fmt.Sprintf("%s-%d", req.EmployeeID, time.Now().UnixNano()),
		EmployeeID:    req.EmployeeID,
		Model:         req.LaptopModel,
	}
	if _, err := s.Vendor.OrderLaptop(ctx, order); err != nil {
		return fmt.Errorf("order laptop: %w", err)
	}
	if err := s.Mail.SendWelcome(ctx, req.Email, req.Name, req.StartDate); err != nil {
		return fmt.Errorf("send welcome mail: %w", err)
	}
	return nil
}
