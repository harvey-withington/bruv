package app

import "testing"

func TestGetBuildInfo(t *testing.T) {
	got := New(Options{Desktop: true}).Server().GetBuildInfo()
	if got.Version != Version || !got.Desktop {
		t.Errorf("GetBuildInfo = %+v", got)
	}
}
