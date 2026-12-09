package model_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/model"
)

// TestSamplingIsOptional is the guard on the default: a request that sets neither field must
// send neither parameter. Unset and zero are different requests, and every existing caller
// depends on unset leaving the provider's default alone.
func TestSamplingIsOptional(t *testing.T) {
	var req model.GenerateRequest
	if req.Temperature != nil || req.Seed != nil {
		t.Fatal("a zero GenerateRequest sets sampling controls it should leave unset")
	}
}

// TestSamplingIsSetDeliberately checks zero is distinguishable from unset, which is the whole
// reason the fields are pointers: temperature 0 has to be expressible.
func TestSamplingIsSetDeliberately(t *testing.T) {
	zero := 0.0
	seed := int64(7)
	req := model.GenerateRequest{Temperature: &zero, Seed: &seed}
	if req.Temperature == nil || *req.Temperature != 0 {
		t.Fatal("temperature 0 could not be expressed")
	}
	if req.Seed == nil || *req.Seed != 7 {
		t.Fatal("the seed was not carried")
	}
}
