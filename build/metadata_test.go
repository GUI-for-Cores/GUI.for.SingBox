package build

import "testing"

func TestReadInfo(t *testing.T) {
	info, err := ReadInfo()
	if err != nil {
		t.Fatalf("ReadInfo() unexpected error: %v", err)
	}
	if info.ProductName == "" {
		t.Fatal("ReadInfo().ProductName is empty")
	}
	if info.Version == "" {
		t.Fatal("ReadInfo().Version is empty")
	}
	if info.CompanyName == "" {
		t.Fatal("ReadInfo().CompanyName is empty")
	}
}
