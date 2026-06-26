package gateway

import "context"

type MockContract struct {
	EvaluateFn       func(ctx context.Context, name string, args ...string) ([]byte, error)
	SubmitFn         func(ctx context.Context, name string, args ...string) ([]byte, error)
	SubmitWithOrgsFn func(ctx context.Context, orgs []string, name string, args ...string) ([]byte, error)
}

func (m *MockContract) EvaluateTransaction(ctx context.Context, name string, args ...string) ([]byte, error) {
	if m.EvaluateFn != nil {
		return m.EvaluateFn(ctx, name, args...)
	}
	return nil, nil
}

func (m *MockContract) SubmitTransaction(ctx context.Context, name string, args ...string) ([]byte, error) {
	return m.SubmitTransactionWithOrgs(ctx, nil, name, args...)
}

func (m *MockContract) SubmitTransactionWithOrgs(ctx context.Context, orgs []string, name string, args ...string) ([]byte, error) {
	if len(orgs) > 0 && m.SubmitWithOrgsFn != nil {
		return m.SubmitWithOrgsFn(ctx, orgs, name, args...)
	}
	if m.SubmitFn != nil {
		return m.SubmitFn(ctx, name, args...)
	}
	return nil, nil
}
