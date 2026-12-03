package service

import (
	"context"

	coreapi "github.com/e2engine/core/api"
	"github.com/e2engine/core/model"
)

type CoreService interface {
	GetEnvironmentsPage(
		ctx context.Context,
		params *coreapi.GetEnvironmentsPageParams,
	) (*model.EnvironmentsPage, error)
	ValidateEnvironment(ctx context.Context, env *model.Environment) error
	CreateEnvironment(ctx context.Context, params *coreapi.CreateEnvironmentParams) (*model.Environment, error)
	GetEnvironment(ctx context.Context, ref string) (*model.Environment, error)
	DeleteEnvironment(ctx context.Context, prefix string) (*model.Environment, error)

	GetTestsPage(ctx context.Context, params *coreapi.GetTestsPageParams) (*model.TestsPage, error)
	ValidateTest(ctx context.Context, test *model.Test) error
	CreateTest(ctx context.Context, params *coreapi.CreateTestParams) (*model.Test, error)
	GetTest(ctx context.Context, ref string) (*model.Test, error)
	DeleteTest(ctx context.Context, prefix string) (*model.Test, error)
	RunTest(ctx context.Context, params coreapi.TestRunRequest) (string, error)

	GetTestSuitesPage(ctx context.Context, params *coreapi.GetTestSuitesPageParams) (*model.TestSuitesPage, error)
	ValidateTestSuite(ctx context.Context, ts *model.TestSuite) error
	CreateTestSuite(
		ctx context.Context,
		params *coreapi.CreateTestSuiteParams,
	) (*model.TestSuite, error)
	GetTestSuite(ctx context.Context, ref string) (*model.TestSuite, error)
	DeleteTestSuite(ctx context.Context, prefix string) (*model.TestSuite, error)
	RunTestSuite(ctx context.Context, params coreapi.TestSuiteRunRequest) (string, error)

	GetTestExecutionsPage(
		ctx context.Context,
		params *coreapi.GetTestExecutionsPageParams,
	) (*model.TestExecutionsPage, error)
	GetTestExecution(ctx context.Context, ref string) (*model.TestExecution, error)
	GetTestExecutionStatus(ctx context.Context, ref string) (model.ExecutionStatus, error)
	DeleteTestExecution(ctx context.Context, prefix string) (*model.TestExecution, error)

	GetTestSuiteExecutionsPage(
		ctx context.Context,
		params *coreapi.GetTestSuiteExecutionsPageParams,
	) (*model.TestSuiteExecutionsPage, error)
	GetTestSuiteExecution(ctx context.Context, ref string) (*model.TestSuiteExecution, error)
	GetTestSuiteExecutionStatus(
		ctx context.Context,
		ref string,
	) (model.ExecutionStatus, error)
	DeleteTestSuiteExecution(ctx context.Context, prefix string) (*model.TestSuiteExecution, error)
}

//go:generate go run -mod=mod go.uber.org/mock/mockgen -source=core.go -destination=mock_core_test.go -package=service
