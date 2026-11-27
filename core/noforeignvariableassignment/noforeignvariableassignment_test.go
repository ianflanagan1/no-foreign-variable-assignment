package noforeignvariableassignment_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-analyzer-no-foreign-variable-assignment/core/noforeignvariableassignment"
)

func TestAssigningAnotherPackagesVariableOrPartOfItsStorageIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noforeignvariableassignment.New(), "example.com/user")
}

func TestReadingAnotherPackagesVariableAndWritingThroughWhatItPointsToPass(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noforeignvariableassignment.New(), "example.com/clean")
}

func TestTheStandardLibrarysAssignmentsAreNotReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noforeignvariableassignment.New(), "flag", "strconv")
}
