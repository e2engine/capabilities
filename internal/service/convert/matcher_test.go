package convert

import (
	corematcher "github.com/e2engine/core/model/matcher"

	"github.com/e2engine/capabilities/model"
)

func stringMatcher(value string) *model.StringMatcher {
	return &model.StringMatcher{
		Operator: model.StringMatchOperatorEquals,
		Value:    value,
	}
}

func coreStringMatcher(value string) *corematcher.String {
	return &corematcher.String{
		Operator: corematcher.StringMatchOperatorEquals,
		Value:    value,
	}
}

func coreStringMatcherMap(key, value string) map[string][]corematcher.String {
	return map[string][]corematcher.String{
		key: {{Operator: corematcher.StringMatchOperatorEquals, Value: value}},
	}
}

func grpcMessageMatcher(value string) *model.GRPCMessageMatcher {
	return &model.GRPCMessageMatcher{
		Operator: model.GRPCMessageMatchOperatorEquals,
		Value:    value,
	}
}

func coreGRPCMessageMatcher(value string) *corematcher.GRPCMessage {
	return &corematcher.GRPCMessage{
		Operator: corematcher.GRPCMessageMatchOperatorEquals,
		Value:    value,
	}
}
