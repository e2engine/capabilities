package model

import "time"

type TestSuitesPage struct {
	TestSuites []TestSuiteSummary `json:"test_suites"`
	Before     string             `json:"before,omitempty"`
	After      string             `json:"after,omitempty"`
}

type TestSuiteSummary struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TestSuite struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Version     string        `json:"version"`
	Description string        `json:"description,omitempty"`
	Selectors   TestSelectors `json:"selectors"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type TestSelectors struct {
	IDs   []string `json:"ids,omitempty"`
	Names []string `json:"names,omitempty"`
	Tags  []string `json:"tags,omitempty"`
}

type DeleteTestSuiteResult struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}
