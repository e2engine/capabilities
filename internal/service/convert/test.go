package convert

import (
	coremodel "github.com/e2engine/core/model"

	"github.com/e2engine/capabilities/model"
)

func TestSummariesFromCore(src []coremodel.Test) []model.TestSummary {
	result := make([]model.TestSummary, len(src))

	for i := range src {
		result[i] = TestSummaryFromCore(&src[i])
	}

	return result
}

func TestSummaryFromCore(src *coremodel.Test) model.TestSummary {
	return model.TestSummary{
		ID:          src.ID,
		Name:        src.Name,
		Version:     src.Version,
		Description: src.Description,
		Tags:        src.Spec.Tags,
		CreatedAt:   src.CreatedAt,
		UpdatedAt:   src.UpdatedAt,
	}
}

func TestFromCore(src *coremodel.Test) model.Test {
	return model.Test{
		ID:          src.ID,
		Name:        src.Name,
		Version:     src.Version,
		Description: src.Description,
		Tags:        src.Spec.Tags,
		Request:     TestRequestFromCore(src.Spec.Request),
		Expect:      TestExpectFromCore(src.Spec.Expect),
		CreatedAt:   src.CreatedAt,
		UpdatedAt:   src.UpdatedAt,
	}
}

func TestRequestFromCore(src coremodel.RequestSpec) model.TestRequest {
	return model.TestRequest{
		HTTP: HTTPRequestFromCore(src.HTTP),
		GRPC: GRPCRequestFromCore(src.GRPC),
	}
}

func TestExpectFromCore(src coremodel.ExpectSpec) model.TestExpect {
	return model.TestExpect{
		HTTP:  HTTPResponsePatternFromCore(src.HTTP),
		GRPC:  GRPCResponsePatternFromCore(src.GRPC),
		Calls: ServiceExpectedCallsListFromCore(src.Calls),
	}
}

func HTTPRequestFromCore(src *coremodel.HTTPRequest) *model.HTTPRequest {
	if src == nil {
		return nil
	}

	return &model.HTTPRequest{
		Method:   src.Method,
		URL:      src.URL,
		Query:    src.Query,
		Headers:  src.Headers,
		Body:     src.Body,
		BodyJSON: src.BodyJSON,
	}
}

func HTTPResponsePatternFromCore(
	src *coremodel.HTTPResponsePattern,
) *model.HTTPResponsePattern {
	if src == nil {
		return nil
	}

	return &model.HTTPResponsePattern{
		StatusCode: src.StatusCode,
		Headers:    StringMatchersMapFromCore(src.Headers),
		Body:       StringMatcherPointerFromCore(src.Body),
		BodyJSON:   StringMatcherPointerFromCore(src.BodyJSON),
	}
}

func GRPCRequestFromCore(src *coremodel.GRPCRequest) *model.GRPCRequest {
	if src == nil {
		return nil
	}

	return &model.GRPCRequest{
		Target:   src.Target,
		Proto:    GRPCProtoFromCore(src.Proto),
		Service:  src.Service,
		Method:   src.Method,
		Metadata: src.Metadata,
		Message:  src.Message,
	}
}

func GRPCResponsePatternFromCore(
	src *coremodel.GRPCResponsePattern,
) *model.GRPCResponsePattern {
	if src == nil {
		return nil
	}

	return &model.GRPCResponsePattern{
		Status:   src.Status,
		Metadata: StringMatchersMapFromCore(src.Metadata),
		Message:  GRPCMessageMatcherFromCore(src.Message),
	}
}

func ServiceExpectedCallsListFromCore(
	src []coremodel.ServiceExpectedCalls,
) []model.ServiceExpectedCalls {
	result := make([]model.ServiceExpectedCalls, len(src))

	for i := range src {
		result[i] = ServiceExpectedCallsFromCore(src[i])
	}

	return result
}

func ServiceExpectedCallsFromCore(
	src coremodel.ServiceExpectedCalls,
) model.ServiceExpectedCalls {
	return model.ServiceExpectedCalls{
		ServiceID: src.ServiceID,
		Count:     src.Count,
		HTTP:      HTTPRequestPatternFromCore(src.HTTP),
		GRPC:      GRPCRequestPatternFromCore(src.GRPC),
	}
}

func HTTPRequestPatternFromCore(
	src *coremodel.HTTPRequestPattern,
) *model.HTTPRequestPattern {
	if src == nil {
		return nil
	}

	return &model.HTTPRequestPattern{
		Method:   src.Method,
		Path:     src.Path,
		Query:    src.Query,
		Headers:  StringMatchersMapFromCore(src.Headers),
		Body:     StringMatcherPointerFromCore(src.Body),
		BodyJSON: StringMatcherPointerFromCore(src.BodyJSON),
	}
}

func GRPCRequestPatternFromCore(
	src *coremodel.GRPCRequestPattern,
) *model.GRPCRequestPattern {
	if src == nil {
		return nil
	}

	return &model.GRPCRequestPattern{
		Service:  src.Service,
		Method:   src.Method,
		Metadata: StringMatchersMapFromCore(src.Metadata),
		Message:  GRPCMessageMatcherFromCore(src.Message),
	}
}

func HTTPResponseFromCore(src *coremodel.HTTPResponse) *model.HTTPResponse {
	if src == nil {
		return nil
	}

	return &model.HTTPResponse{
		StatusCode: src.StatusCode,
		Headers:    src.Headers,
		Body:       src.Body,
		BodyJSON:   src.BodyJSON,
	}
}

func GRPCResponseFromCore(src *coremodel.GRPCResponse) *model.GRPCResponse {
	if src == nil {
		return nil
	}

	return &model.GRPCResponse{
		Status:   src.Status,
		Metadata: src.Metadata,
		Message:  src.Message,
	}
}

func TestRequestToCore(src model.TestRequest) coremodel.RequestSpec {
	return coremodel.RequestSpec{
		HTTP: HTTPRequestToCore(src.HTTP),
		GRPC: GRPCRequestToCore(src.GRPC),
	}
}

func TestExpectToCore(src model.TestExpect) coremodel.ExpectSpec {
	return coremodel.ExpectSpec{
		HTTP:  HTTPResponsePatternToCore(src.HTTP),
		GRPC:  GRPCResponsePatternToCore(src.GRPC),
		Calls: ServiceExpectedCallsListToCore(src.Calls),
	}
}

func HTTPRequestToCore(src *model.HTTPRequest) *coremodel.HTTPRequest {
	if src == nil {
		return nil
	}

	return &coremodel.HTTPRequest{
		Method:   src.Method,
		URL:      src.URL,
		Query:    src.Query,
		Headers:  src.Headers,
		Body:     src.Body,
		BodyJSON: src.BodyJSON,
	}
}

func HTTPResponsePatternToCore(
	src *model.HTTPResponsePattern,
) *coremodel.HTTPResponsePattern {
	if src == nil {
		return nil
	}

	return &coremodel.HTTPResponsePattern{
		StatusCode: src.StatusCode,
		Headers:    StringMatchersMapToCore(src.Headers),
		Body:       StringMatcherPointerToCore(src.Body),
		BodyJSON:   StringMatcherPointerToCore(src.BodyJSON),
	}
}

func GRPCRequestToCore(src *model.GRPCRequest) *coremodel.GRPCRequest {
	if src == nil {
		return nil
	}

	return &coremodel.GRPCRequest{
		Target:   src.Target,
		Proto:    GRPCProtoToCore(src.Proto),
		Service:  src.Service,
		Method:   src.Method,
		Metadata: src.Metadata,
		Message:  src.Message,
	}
}

func GRPCResponsePatternToCore(
	src *model.GRPCResponsePattern,
) *coremodel.GRPCResponsePattern {
	if src == nil {
		return nil
	}

	return &coremodel.GRPCResponsePattern{
		Status:   src.Status,
		Metadata: StringMatchersMapToCore(src.Metadata),
		Message:  GRPCMessageMatcherToCore(src.Message),
	}
}

func ServiceExpectedCallsListToCore(
	src []model.ServiceExpectedCalls,
) []coremodel.ServiceExpectedCalls {
	result := make([]coremodel.ServiceExpectedCalls, len(src))

	for i := range src {
		result[i] = ServiceExpectedCallsToCore(src[i])
	}

	return result
}

func ServiceExpectedCallsToCore(
	src model.ServiceExpectedCalls,
) coremodel.ServiceExpectedCalls {
	return coremodel.ServiceExpectedCalls{
		ServiceID: src.ServiceID,
		Count:     src.Count,
		HTTP:      HTTPRequestPatternToCore(src.HTTP),
		GRPC:      GRPCRequestPatternToCore(src.GRPC),
	}
}

func HTTPRequestPatternToCore(
	src *model.HTTPRequestPattern,
) *coremodel.HTTPRequestPattern {
	if src == nil {
		return nil
	}

	return &coremodel.HTTPRequestPattern{
		Method:   src.Method,
		Path:     src.Path,
		Query:    src.Query,
		Headers:  StringMatchersMapToCore(src.Headers),
		Body:     StringMatcherPointerToCore(src.Body),
		BodyJSON: StringMatcherPointerToCore(src.BodyJSON),
	}
}

func GRPCRequestPatternToCore(
	src *model.GRPCRequestPattern,
) *coremodel.GRPCRequestPattern {
	if src == nil {
		return nil
	}

	return &coremodel.GRPCRequestPattern{
		Service:  src.Service,
		Method:   src.Method,
		Metadata: StringMatchersMapToCore(src.Metadata),
		Message:  GRPCMessageMatcherToCore(src.Message),
	}
}

func HTTPResponseToCore(src *model.HTTPResponse) *coremodel.HTTPResponse {
	if src == nil {
		return nil
	}

	return &coremodel.HTTPResponse{
		StatusCode: src.StatusCode,
		Headers:    src.Headers,
		Body:       src.Body,
		BodyJSON:   src.BodyJSON,
	}
}

func GRPCResponseToCore(src *model.GRPCResponse) *coremodel.GRPCResponse {
	if src == nil {
		return nil
	}

	return &coremodel.GRPCResponse{
		Status:   src.Status,
		Metadata: src.Metadata,
		Message:  src.Message,
	}
}
