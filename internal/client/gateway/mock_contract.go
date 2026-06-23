package gateway

import "context"

type MockContract struct {
	EvaluateFn func(ctx context.Context, name string, args ...string) ([]byte, error)
	SubmitFn   func(ctx context.Context, name string, args ...string) ([]byte, error)
}

func (m *MockContract) EvaluateTransaction(ctx context.Context, name string, args ...string) ([]byte, error) {
	if m.EvaluateFn != nil {
		return m.EvaluateFn(ctx, name, args...)
	}
	return nil, nil
}

func (m *MockContract) SubmitTransaction(ctx context.Context, name string, args ...string) ([]byte, error) {
	if m.SubmitFn != nil {
		return m.SubmitFn(ctx, name, args...)
	}
	return nil, nil
}
