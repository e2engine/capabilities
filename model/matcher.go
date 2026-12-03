package model

type StringMatcher struct {
	Operator StringMatchOperator `json:"operator"`
	Value    string              `json:"value,omitempty"`
}

type StringMatchOperator string

const (
	StringMatchOperatorEquals   StringMatchOperator = "equals"
	StringMatchOperatorExists   StringMatchOperator = "exists"
	StringMatchOperatorNonEmpty StringMatchOperator = "nonempty"
)

type GRPCMessageMatcher struct {
	Operator GRPCMessageMatchOperator `json:"operator"`
	Value    string                   `json:"value,omitempty"`
}

type GRPCMessageMatchOperator string

const (
	GRPCMessageMatchOperatorEquals   GRPCMessageMatchOperator = "equals"
	GRPCMessageMatchOperatorNonEmpty GRPCMessageMatchOperator = "nonempty"
)
