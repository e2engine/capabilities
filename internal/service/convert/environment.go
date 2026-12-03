package convert

import (
	coremodel "github.com/e2engine/core/model"

	"github.com/e2engine/capabilities/model"
)

func EnvironmentSummariesFromCore(src []coremodel.Environment) []model.EnvironmentSummary {
	result := make([]model.EnvironmentSummary, len(src))

	for i := range src {
		result[i] = EnvironmentSummaryFromCore(&src[i])
	}

	return result
}

func EnvironmentSummaryFromCore(src *coremodel.Environment) model.EnvironmentSummary {
	return model.EnvironmentSummary{
		ID:          src.ID,
		Name:        src.Name,
		Version:     src.Version,
		Description: src.Description,
		CreatedAt:   src.CreatedAt,
		UpdatedAt:   src.UpdatedAt,
	}
}

func EnvironmentFromCore(src *coremodel.Environment) model.Environment {
	return model.Environment{
		ID:          src.ID,
		Name:        src.Name,
		Version:     src.Version,
		Description: src.Description,
		Services:    ServicesFromCore(src.Spec.Services),
		CreatedAt:   src.CreatedAt,
		UpdatedAt:   src.UpdatedAt,
	}
}

func ServicesFromCore(src []coremodel.ServiceSpec) []model.EnvironmentService {
	result := make([]model.EnvironmentService, len(src))

	for i := range src {
		result[i] = ServiceFromCore(&src[i])
	}

	return result
}

func ServiceFromCore(src *coremodel.ServiceSpec) model.EnvironmentService {
	return model.EnvironmentService{
		ID:              src.ID,
		Kind:            model.ServiceKind(src.Kind),
		Mode:            model.ServiceMode(src.Mode),
		E2EnginePort:    src.E2EnginePort,
		Target:          src.Target,
		RequestDefaults: RequestDefaultsFromCore(src.RequestDefaults),
		Fixtures:        FixturesFromCore(src.Fixtures),
		Proto:           GRPCProtoFromCore(src.Proto),
	}
}

func RequestDefaultsFromCore(src *coremodel.RequestDefaults) *model.RequestDefaults {
	if src == nil {
		return nil
	}

	return &model.RequestDefaults{
		Headers:  src.Headers,
		Metadata: src.Metadata,
	}
}

func FixturesFromCore(src []coremodel.FixtureSpec) []model.Fixture {
	result := make([]model.Fixture, len(src))

	for i := range src {
		result[i] = FixtureFromCore(src[i])
	}

	return result
}

func FixtureFromCore(src coremodel.FixtureSpec) model.Fixture {
	return model.Fixture{
		When: FixtureWhenFromCore(src.When),
		Then: FixtureThenFromCore(src.Then),
	}
}

func FixtureWhenFromCore(src coremodel.FixtureWhen) model.FixtureWhen {
	return model.FixtureWhen{
		HTTP: HTTPRequestPatternFromCore(src.HTTP),
		GRPC: GRPCRequestPatternFromCore(src.GRPC),
	}
}

func FixtureThenFromCore(src coremodel.FixtureThen) model.FixtureThen {
	return model.FixtureThen{
		HTTP: HTTPResponseFromCore(src.HTTP),
		GRPC: GRPCResponseFromCore(src.GRPC),
	}
}

func GRPCProtoFromCore(src *coremodel.GRPCProtoSpec) *model.GRPCProto {
	if src == nil {
		return nil
	}

	return &model.GRPCProto{
		External: GRPCExternalProtoFromCore(src.External),
		Internal: GRPCInternalProtoFromCore(src.Internal),
	}
}

func GRPCExternalProtoFromCore(
	src *coremodel.GRPCExternalProtoSpec,
) *model.GRPCExternalProto {
	if src == nil {
		return nil
	}

	return &model.GRPCExternalProto{
		File:      src.File,
		BufModule: src.BufModule,
		Service:   src.Service,
	}
}

func GRPCInternalProtoFromCore(
	src *coremodel.GRPCInternalProtoSpec,
) *model.GRPCInternalProto {
	if src == nil {
		return nil
	}

	return &model.GRPCInternalProto{
		Package: src.Package,
		Service: src.Service,
		Methods: GRPCMethodsFromCore(src.Methods),
	}
}

func GRPCMethodsFromCore(src []coremodel.GRPCMethodSpec) []model.GRPCMethod {
	result := make([]model.GRPCMethod, len(src))

	for i := range src {
		result[i] = GRPCMethodFromCore(src[i])
	}

	return result
}

func GRPCMethodFromCore(src coremodel.GRPCMethodSpec) model.GRPCMethod {
	return model.GRPCMethod{
		Name:     src.Name,
		Request:  GRPCMessageFromCore(src.Request),
		Response: GRPCMessageFromCore(src.Response),
	}
}

func GRPCMessageFromCore(src coremodel.GRPCMessageSpec) model.GRPCMessage {
	return model.GRPCMessage{
		Fields: GRPCFieldsFromCore(src.Fields),
	}
}

func GRPCFieldsFromCore(src []coremodel.GRPCFieldSpec) []model.GRPCField {
	result := make([]model.GRPCField, len(src))

	for i := range src {
		result[i] = GRPCFieldFromCore(src[i])
	}

	return result
}

func GRPCFieldFromCore(src coremodel.GRPCFieldSpec) model.GRPCField {
	return model.GRPCField{
		Name:     src.Name,
		Type:     model.GRPCFieldType(src.Type),
		Repeated: src.Repeated,
	}
}

func ServicesToCore(src []model.EnvironmentService) []coremodel.ServiceSpec {
	result := make([]coremodel.ServiceSpec, len(src))

	for i := range src {
		result[i] = ServiceToCore(&src[i])
	}

	return result
}

func ServiceToCore(src *model.EnvironmentService) coremodel.ServiceSpec {
	return coremodel.ServiceSpec{
		ID:              src.ID,
		Kind:            coremodel.ServiceKind(src.Kind),
		Mode:            coremodel.ServiceMode(src.Mode),
		E2EnginePort:    src.E2EnginePort,
		Target:          src.Target,
		RequestDefaults: RequestDefaultsToCore(src.RequestDefaults),
		Fixtures:        FixturesToCore(src.Fixtures),
		Proto:           GRPCProtoToCore(src.Proto),
	}
}

func RequestDefaultsToCore(src *model.RequestDefaults) *coremodel.RequestDefaults {
	if src == nil {
		return nil
	}

	return &coremodel.RequestDefaults{
		Headers:  src.Headers,
		Metadata: src.Metadata,
	}
}

func FixturesToCore(src []model.Fixture) []coremodel.FixtureSpec {
	result := make([]coremodel.FixtureSpec, len(src))

	for i := range src {
		result[i] = FixtureToCore(src[i])
	}

	return result
}

func FixtureToCore(src model.Fixture) coremodel.FixtureSpec {
	return coremodel.FixtureSpec{
		When: FixtureWhenToCore(src.When),
		Then: FixtureThenToCore(src.Then),
	}
}

func FixtureWhenToCore(src model.FixtureWhen) coremodel.FixtureWhen {
	return coremodel.FixtureWhen{
		HTTP: HTTPRequestPatternToCore(src.HTTP),
		GRPC: GRPCRequestPatternToCore(src.GRPC),
	}
}

func FixtureThenToCore(src model.FixtureThen) coremodel.FixtureThen {
	return coremodel.FixtureThen{
		HTTP: HTTPResponseToCore(src.HTTP),
		GRPC: GRPCResponseToCore(src.GRPC),
	}
}

func GRPCProtoToCore(src *model.GRPCProto) *coremodel.GRPCProtoSpec {
	if src == nil {
		return nil
	}

	return &coremodel.GRPCProtoSpec{
		External: GRPCExternalProtoToCore(src.External),
		Internal: GRPCInternalProtoToCore(src.Internal),
	}
}

func GRPCExternalProtoToCore(
	src *model.GRPCExternalProto,
) *coremodel.GRPCExternalProtoSpec {
	if src == nil {
		return nil
	}

	return &coremodel.GRPCExternalProtoSpec{
		File:      src.File,
		BufModule: src.BufModule,
		Service:   src.Service,
	}
}

func GRPCInternalProtoToCore(
	src *model.GRPCInternalProto,
) *coremodel.GRPCInternalProtoSpec {
	if src == nil {
		return nil
	}

	return &coremodel.GRPCInternalProtoSpec{
		Package: src.Package,
		Service: src.Service,
		Methods: GRPCMethodsToCore(src.Methods),
	}
}

func GRPCMethodsToCore(src []model.GRPCMethod) []coremodel.GRPCMethodSpec {
	result := make([]coremodel.GRPCMethodSpec, len(src))

	for i := range src {
		result[i] = GRPCMethodToCore(src[i])
	}

	return result
}

func GRPCMethodToCore(src model.GRPCMethod) coremodel.GRPCMethodSpec {
	return coremodel.GRPCMethodSpec{
		Name:     src.Name,
		Request:  GRPCMessageToCore(src.Request),
		Response: GRPCMessageToCore(src.Response),
	}
}

func GRPCMessageToCore(src model.GRPCMessage) coremodel.GRPCMessageSpec {
	return coremodel.GRPCMessageSpec{
		Fields: GRPCFieldsToCore(src.Fields),
	}
}

func GRPCFieldsToCore(src []model.GRPCField) []coremodel.GRPCFieldSpec {
	result := make([]coremodel.GRPCFieldSpec, len(src))

	for i := range src {
		result[i] = GRPCFieldToCore(src[i])
	}

	return result
}

func GRPCFieldToCore(src model.GRPCField) coremodel.GRPCFieldSpec {
	return coremodel.GRPCFieldSpec{
		Name:     src.Name,
		Type:     coremodel.GRPCFieldType(src.Type),
		Repeated: src.Repeated,
	}
}
