package convert

import (
	corematcher "github.com/e2engine/core/model/matcher"

	"github.com/e2engine/capabilities/model"
)

func StringMatcherFromCore(src corematcher.String) model.StringMatcher {
	return model.StringMatcher{
		Operator: model.StringMatchOperator(src.Operator),
		Value:    src.Value,
	}
}

func StringMatcherToCore(src model.StringMatcher) corematcher.String {
	return corematcher.String{
		Operator: corematcher.StringMatchOperator(src.Operator),
		Value:    src.Value,
	}
}

func StringMatcherPointerFromCore(src *corematcher.String) *model.StringMatcher {
	if src == nil {
		return nil
	}

	result := StringMatcherFromCore(*src)

	return &result
}

func StringMatcherPointerToCore(src *model.StringMatcher) *corematcher.String {
	if src == nil {
		return nil
	}

	result := StringMatcherToCore(*src)

	return &result
}

func StringMatchersMapFromCore(
	src map[string][]corematcher.String,
) map[string][]model.StringMatcher {
	if src == nil {
		return nil
	}

	result := make(map[string][]model.StringMatcher, len(src))
	for key, values := range src {
		converted := make([]model.StringMatcher, len(values))
		for i := range values {
			converted[i] = StringMatcherFromCore(values[i])
		}
		result[key] = converted
	}

	return result
}

func StringMatchersMapToCore(
	src map[string][]model.StringMatcher,
) map[string][]corematcher.String {
	if src == nil {
		return nil
	}

	result := make(map[string][]corematcher.String, len(src))
	for key, values := range src {
		converted := make([]corematcher.String, len(values))
		for i := range values {
			converted[i] = StringMatcherToCore(values[i])
		}
		result[key] = converted
	}

	return result
}

func GRPCMessageMatcherFromCore(
	src *corematcher.GRPCMessage,
) *model.GRPCMessageMatcher {
	if src == nil {
		return nil
	}

	return &model.GRPCMessageMatcher{
		Operator: model.GRPCMessageMatchOperator(src.Operator),
		Value:    src.Value,
	}
}

func GRPCMessageMatcherToCore(
	src *model.GRPCMessageMatcher,
) *corematcher.GRPCMessage {
	if src == nil {
		return nil
	}

	return &corematcher.GRPCMessage{
		Operator: corematcher.GRPCMessageMatchOperator(src.Operator),
		Value:    src.Value,
	}
}
