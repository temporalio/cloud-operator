package server

import (
	"context"

	tcloudservicev1 "go.temporal.io/cloud-sdk/api/cloudservice/v1"
)

type CreateConnectivityRuleFunc func(
	context.Context,
	*tcloudservicev1.CreateConnectivityRuleRequest,
) (*tcloudservicev1.CreateConnectivityRuleResponse, error)

// WithCreateConnectivityRule sets the fake server's CreateConnectivityRule
// function override.
func WithCreateConnectivityRule(fn CreateConnectivityRuleFunc) NewOption {
	return func(s *fakeServer) {
		s.createConnectivityRuleFunc = fn
	}
}

// OnCreateConnectivityRule lets tests validate arguments passed to
// CreateConnectivityRule and set its response.
func OnCreateConnectivityRule(
	asserter func(*tcloudservicev1.CreateConnectivityRuleRequest),
	returner func() (*tcloudservicev1.CreateConnectivityRuleResponse, error),
) NewOption {
	return func(s *fakeServer) {
		fn := func(
			ctx context.Context, req *tcloudservicev1.CreateConnectivityRuleRequest,
		) (*tcloudservicev1.CreateConnectivityRuleResponse, error) {
			if asserter != nil {
				asserter(req)
			}
			if returner == nil {
				return &tcloudservicev1.CreateConnectivityRuleResponse{}, nil
			}
			resp, err := returner()
			if resp == nil && err == nil {
				resp = &tcloudservicev1.CreateConnectivityRuleResponse{}
			}
			return resp, err
		}
		s.createConnectivityRuleFunc = fn
	}
}

// OnCreateConnectivityRuleReturn sets the response returned by
// CreateConnectivityRule.
func OnCreateConnectivityRuleReturn(
	resp *tcloudservicev1.CreateConnectivityRuleResponse,
	err error,
) NewOption {
	if resp == nil && err == nil {
		resp = &tcloudservicev1.CreateConnectivityRuleResponse{}
	}
	return func(s *fakeServer) {
		fn := func(
			context.Context, *tcloudservicev1.CreateConnectivityRuleRequest,
		) (*tcloudservicev1.CreateConnectivityRuleResponse, error) {
			return resp, err
		}
		s.createConnectivityRuleFunc = fn
	}
}

func (s fakeServer) CreateConnectivityRule(
	ctx context.Context,
	req *tcloudservicev1.CreateConnectivityRuleRequest,
) (*tcloudservicev1.CreateConnectivityRuleResponse, error) {
	if s.createConnectivityRuleFunc != nil {
		return s.createConnectivityRuleFunc(ctx, req)
	}
	return s.UnimplementedCloudServiceServer.CreateConnectivityRule(ctx, req)
}

type GetConnectivityRuleFunc func(
	context.Context,
	*tcloudservicev1.GetConnectivityRuleRequest,
) (*tcloudservicev1.GetConnectivityRuleResponse, error)

// WithGetConnectivityRule sets the fake server's GetConnectivityRule function
// override.
func WithGetConnectivityRule(fn GetConnectivityRuleFunc) NewOption {
	return func(s *fakeServer) {
		s.getConnectivityRuleFunc = fn
	}
}

// OnGetConnectivityRule lets tests validate arguments passed to
// GetConnectivityRule and set its response.
func OnGetConnectivityRule(
	asserter func(*tcloudservicev1.GetConnectivityRuleRequest),
	returner func() (*tcloudservicev1.GetConnectivityRuleResponse, error),
) NewOption {
	return func(s *fakeServer) {
		fn := func(
			ctx context.Context, req *tcloudservicev1.GetConnectivityRuleRequest,
		) (*tcloudservicev1.GetConnectivityRuleResponse, error) {
			if asserter != nil {
				asserter(req)
			}
			if returner == nil {
				return &tcloudservicev1.GetConnectivityRuleResponse{}, nil
			}
			resp, err := returner()
			if resp == nil && err == nil {
				resp = &tcloudservicev1.GetConnectivityRuleResponse{}
			}
			return resp, err
		}
		s.getConnectivityRuleFunc = fn
	}
}

// OnGetConnectivityRuleReturn sets the response returned by GetConnectivityRule.
func OnGetConnectivityRuleReturn(
	resp *tcloudservicev1.GetConnectivityRuleResponse,
	err error,
) NewOption {
	if resp == nil && err == nil {
		resp = &tcloudservicev1.GetConnectivityRuleResponse{}
	}
	return func(s *fakeServer) {
		fn := func(
			context.Context, *tcloudservicev1.GetConnectivityRuleRequest,
		) (*tcloudservicev1.GetConnectivityRuleResponse, error) {
			return resp, err
		}
		s.getConnectivityRuleFunc = fn
	}
}

func (s fakeServer) GetConnectivityRule(
	ctx context.Context,
	req *tcloudservicev1.GetConnectivityRuleRequest,
) (*tcloudservicev1.GetConnectivityRuleResponse, error) {
	if s.getConnectivityRuleFunc != nil {
		return s.getConnectivityRuleFunc(ctx, req)
	}
	return s.UnimplementedCloudServiceServer.GetConnectivityRule(ctx, req)
}

type DeleteConnectivityRuleFunc func(
	context.Context,
	*tcloudservicev1.DeleteConnectivityRuleRequest,
) (*tcloudservicev1.DeleteConnectivityRuleResponse, error)

// WithDeleteConnectivityRule sets the fake server's DeleteConnectivityRule
// function override.
func WithDeleteConnectivityRule(fn DeleteConnectivityRuleFunc) NewOption {
	return func(s *fakeServer) {
		s.deleteConnectivityRuleFunc = fn
	}
}

// OnDeleteConnectivityRule lets tests validate arguments passed to
// DeleteConnectivityRule and set its response.
func OnDeleteConnectivityRule(
	asserter func(*tcloudservicev1.DeleteConnectivityRuleRequest),
	returner func() (*tcloudservicev1.DeleteConnectivityRuleResponse, error),
) NewOption {
	return func(s *fakeServer) {
		fn := func(
			ctx context.Context, req *tcloudservicev1.DeleteConnectivityRuleRequest,
		) (*tcloudservicev1.DeleteConnectivityRuleResponse, error) {
			if asserter != nil {
				asserter(req)
			}
			if returner == nil {
				return &tcloudservicev1.DeleteConnectivityRuleResponse{}, nil
			}
			resp, err := returner()
			if resp == nil && err == nil {
				resp = &tcloudservicev1.DeleteConnectivityRuleResponse{}
			}
			return resp, err
		}
		s.deleteConnectivityRuleFunc = fn
	}
}

// OnDeleteConnectivityRuleReturn sets the response returned by
// DeleteConnectivityRule.
func OnDeleteConnectivityRuleReturn(
	resp *tcloudservicev1.DeleteConnectivityRuleResponse,
	err error,
) NewOption {
	if resp == nil && err == nil {
		resp = &tcloudservicev1.DeleteConnectivityRuleResponse{}
	}
	return func(s *fakeServer) {
		fn := func(
			context.Context, *tcloudservicev1.DeleteConnectivityRuleRequest,
		) (*tcloudservicev1.DeleteConnectivityRuleResponse, error) {
			return resp, err
		}
		s.deleteConnectivityRuleFunc = fn
	}
}

func (s fakeServer) DeleteConnectivityRule(
	ctx context.Context,
	req *tcloudservicev1.DeleteConnectivityRuleRequest,
) (*tcloudservicev1.DeleteConnectivityRuleResponse, error) {
	if s.deleteConnectivityRuleFunc != nil {
		return s.deleteConnectivityRuleFunc(ctx, req)
	}
	return s.UnimplementedCloudServiceServer.DeleteConnectivityRule(ctx, req)
}
