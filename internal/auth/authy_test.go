package auth

import (
	"log"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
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

func TestJWT(t *testing.T) {
	coffeeID := uuid.New()
	beanID := uuid.New()
	roastID := uuid.New()

	token1, err := MakeJWT(coffeeID, "Coffee", (2 * time.Second))
	if err != nil {
		t.Errorf("Could not create token: %v", err)
	}

	token2, err := MakeJWT(beanID, "Beans", (2 * time.Second))
	if err != nil {
		t.Errorf("Could not create beans token: %v", err)
	}
	token3, err := MakeJWT(roastID, "DarkRoast", (2 * time.Second))
	if err != nil {
		t.Errorf("Could not create token: %v", err)
	}

	expiredToken, err := MakeJWT(uuid.New(), "oofouch", -time.Hour)
	if err != nil {
		t.Errorf("Could not create token: %v", err)
	}

	tests := []struct {
		name     string
		token    string
		secret   string
		wantID   uuid.UUID
		wantFail bool
	}{
		{
			name:     "Coffee Test",
			token:    token1,
			secret:   "Coffee",
			wantID:   coffeeID,
			wantFail: false,
		},
		{
			name:     "Bean Test",
			token:    token2,
			secret:   "Beans",
			wantID:   beanID,
			wantFail: false,
		},
		{
			name:     "Dark Roast Test",
			token:    token3,
			secret:   "DarkRoast",
			wantID:   roastID,
			wantFail: false,
		},
		{
			name:     "super garbage",
			token:    "",
			secret:   "",
			wantID:   uuid.Nil,
			wantFail: true,
		},
		{
			name:     "wrong secret",
			token:    token1,
			secret:   "DarkRoast",
			wantID:   uuid.Nil,
			wantFail: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			idGet, err := ValidateJWT(tc.token, tc.secret)
			if err != nil && tc.wantFail == false {
				t.Errorf("token %v validation failed: %v", tc.name, err)
			}
			if err == nil && tc.wantFail == true {
				t.Errorf("Test %v should have failed!", tc.name)
			}
			if idGet != tc.wantID {
				t.Errorf("%v should match %v", idGet, tc.wantID)
			}
		})
	}

	//testing timer
	_, err = ValidateJWT(expiredToken, "oofouch")
	if err == nil {
		t.Errorf("token %v should be expired!: %v", "oofouch", err)
	}
}

func TestBearer(t *testing.T) {
	headers1 := http.Header{
		"Authorization": []string{"Bearer iAmNotaTeapot"},
		"Content-Type":  []string{"application/json"},
	}
	headers2 := http.Header{
		"Accept": []string{"application/json", "text/plain"},
	}

	cleaned, err := GetBearerToken(headers1)
	if err != nil {
		t.Errorf("this is supposed to work: %v", err)
	}
	log.Println(cleaned)

	_, err = GetBearerToken(headers2)
	if err == nil {
		t.Errorf("this is not supposed to work")
	}
}
