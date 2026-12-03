package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheLandingPageRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Auth/Login")
}
