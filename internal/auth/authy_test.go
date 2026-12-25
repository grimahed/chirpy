package auth

import (
	"testing"
)

func TestPasswordHash(t *testing.T) {

	coffeeHash, err := HashPassword("Coffee")
	if err != nil {
		t.Fatalf("Failed to create coffee hash: %v", err)
	}

	beanHash, err := HashPassword("Beans")
	if err != nil {
		t.Fatalf("Failed to make bean hash: %v", err)
	}

	garbageHash, err := HashPassword("Garbage")
	if err != nil {
		t.Fatalf("Failed to create garbage: %v", err)
	}

	tests := []struct {
		name        string
		password    string
		hash        string
		shouldMatch bool
		wantFail    bool
	}{
		{
			name:        "coffee test",
			password:    "Coffee",
			hash:        coffeeHash,
			shouldMatch: true,
			wantFail:    false,
		},
		{
			name:        "bean test",
			password:    "Beans",
			hash:        beanHash,
			shouldMatch: true,
			wantFail:    false,
		},
		{
			name:        "failed coffee",
			password:    "Coffee",
			hash:        garbageHash,
			shouldMatch: false,
			wantFail:    false,
		},
		{
			name:        "super garbage",
			password:    "Beans",
			hash:        "uhohstinky",
			shouldMatch: false,
			wantFail:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			valid, err := CheckPasswordHash(tc.password, tc.hash)
			if (err != nil) != tc.wantFail {
				t.Errorf("should have failed: %v", err)
			}

			if valid != tc.shouldMatch {
				t.Errorf("Did not match hash or vice versa %s", tc.name)
			}
		})
	}
}
