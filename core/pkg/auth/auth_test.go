package auth

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashPasswordDefaultCostAndOverride(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	cost, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		t.Fatal(err)
	}
	if cost != DefaultPasswordCost {
		t.Fatalf("default bcrypt cost = %d, want %d", cost, DefaultPasswordCost)
	}

	t.Run("override", func(t *testing.T) {
		SetPasswordCostForTest(t, bcrypt.MinCost)
		fast, err := HashPassword("correct horse battery staple")
		if err != nil {
			t.Fatal(err)
		}
		if c, err := bcrypt.Cost([]byte(fast)); err != nil || c != bcrypt.MinCost {
			t.Fatalf("overridden cost = %d (%v), want %d", c, err, bcrypt.MinCost)
		}
		if !PasswordMatches(fast, "correct horse battery staple") {
			t.Fatal("PasswordMatches rejected matching password")
		}
		if PasswordMatches(fast, "wrong password") {
			t.Fatal("PasswordMatches accepted wrong password")
		}
	})

	if got := int(passwordCost.Load()); got != DefaultPasswordCost {
		t.Fatalf("passwordCost after cleanup = %d, want %d", got, DefaultPasswordCost)
	}
}
