package service

import (
	"context"
	"log"
)

type MockSMSProvider struct{}

func NewMockSMSProvider() *MockSMSProvider {
	return &MockSMSProvider{}
}

func (p *MockSMSProvider) SendSMS(ctx context.Context, phone string, message string) error {
	log.Printf("[MOCK SMS] to=%s message=%s", phone, message)
	return nil
}
